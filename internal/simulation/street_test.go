// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A sized town's street runs south past the corner, a home on each side of
// every row, each with a numbered front door; the seed names the street and
// decides who lives where.
func TestHomesOnTheStreet(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownTown, 0, nil)
	b := c.town
	homes := len(b.Homes)
	if b.ContentVersion != latestContentVersion || b.streetRows() != (homes+len(b.Businesses)-b.trailSiteCount()-b.publicRows()+1)/2 || len(b.Cells) != b.streetPlan(b.streetStations()).height || b.StreetName() == "" { // The workplace takes a plot too (workplace_floor.go); the sites at the edge of town stand on the trail (trail_sites.go).
		t.Fatal(b.ContentVersion, len(b.Cells), b.Street)
	}
	numbers := map[int]bool{}
	for i, h := range b.Homes {
		id := h.Owner
		door := b.Entities[h.Door] // Named for the family (readable.go).
		if numbers[h.Number] || h.Number < 1 || h.Number > homes+len(b.Businesses)+1 || door.Kind != Door || door.Open ||
			door.Name != b.doorName(&b.Homes[i]) || !strings.HasSuffix(door.Name, "door") && !strings.Contains(door.Name, " door at number ") && !b.castHome(&b.Homes[i]) ||
			!slices.ContainsFunc(b.allPlots(), func(p plot) bool {
				return p.number == h.Number && p.door == door.Placement.Cell && p.front == h.Outside
			}) ||
			manhattanDistance(h.Outside, door.Placement.Cell) != 1 || !b.isFloorCell(h.Outside) || !b.isFloorCell(door.Placement.Cell) {
			t.Fatal(id, h, door)
		}
		numbers[h.Number] = true
		if want := fmt.Sprint(h.Number, " ", b.StreetName()); b.Address(id) != want {
			t.Fatal(b.Address(id), want)
		}
	}
	// The same seed lays the same street; others, others.
	again := townOf(t, 42, TownTown, 0, nil).town
	differs := false
	for seed := int64(43); seed < 48; seed++ {
		other := townOf(t, seed, TownTown, 0, nil).town
		differs = differs || other.Street != b.Street || other.Homes[0].Number != b.Homes[0].Number
	}
	if again.Street != b.Street || again.Homes[0].Number != b.Homes[0].Number || !differs {
		t.Fatal("the seed doesn't decide the street")
	}
	if !restores(t, b, c) {
		t.Fatal("a town with a street doesn't restore")
	}
}

// The player walks down the street, sees the front doors, and can knock on
// one, but someone else's front door is locked.
func TestWalkingDownTheStreet(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := townOf(t, 42, TownCustom, 9, nil)
	b := c.town
	h := b.Homes[0]
	moveTo(b, player, Placement{Cell: h.Outside})
	scene, err := (State{Clock: c.clock, Town: b}).Scene(c.scope, player)
	if err != nil || !strings.Contains(scene.Text, "closed "+b.Entities[h.Door].Name) {
		t.Fatal(scene.Text, err)
	}
	if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, ActionArgs{Target: h.Door})); r.Status == "accepted" || r.Message != "The "+b.Entities[h.Door].Name+" is locked." {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "knock", ActionKnock, ActionArgs{Target: h.Door})); r.Status != "accepted" {
		t.Fatal(r)
	}
	// The street joins its head: the player walks back up it, whichever way it bends (street_plan.go).
	for i := range 40 {
		at := c.town.Entities[player].Placement.Cell
		if at.Y < roomHeight {
			break
		}
		_, dir, ok := c.town.routeStep(at, func(p CellPosition) bool { return p.FloorID == c.town.FloorID && p.Y < roomHeight })
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("north-", i), ActionMove, ActionArgs{Direction: dir})); !ok || r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.town.Entities[player].Placement.Cell.Y >= roomHeight {
		t.Fatal("the street doesn't reach the corner")
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore after a walk")
	}
}

// A pack can name the streets; a tampered street is rejected; a town made at
// the first step keeps its one short street.
func TestBrokenStreetIsRejected(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"lanes", 1}, StreetNames: &ListEdit[NameEntry]{Mode: ListReplace, Entries: []NameEntry{{ID: "gin-lane", Name: "Gin Lane"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if b := townOf(t, 42, TownVillage, 0, lists).town; b.StreetName() != "Gin Lane" {
		t.Fatal(b.StreetName())
	}
	for name, breakIt := range map[string]func(*Town){
		"no street name": func(b *Town) { b.Street = "" },
		"unknown street": func(b *Town) { b.Street = "nowhere-road" },
		"extra row":      func(b *Town) { b.Cells = append(b.Cells, slices.Clone(b.Cells[len(b.Cells)-1])) },
		"short row":      func(b *Town) { b.Cells[len(b.Cells)-1] = b.Cells[len(b.Cells)-1][:3] },
		"same number":    func(b *Town) { b.Homes[1].Number = b.Homes[0].Number },
		"hole in a wall": func(b *Town) {
			for y := roomHeight; y < len(b.Cells); y++ {
				for x := range b.Cells[y] {
					if b.Cells[y][x].Wall {
						b.Cells[y][x].Wall = false
						return
					}
				}
			}
		},
		"door moved": func(b *Town) {
			d := b.Entities[b.Homes[0].Door]
			d.Placement.Cell = b.Homes[0].Outside
			b.Entities[b.Homes[0].Door] = d
		},
		"door renamed": func(b *Town) {
			d := b.Entities[b.Homes[0].Door]
			d.Name = "door"
			b.Entities[b.Homes[0].Door] = d
		},
	} {
		b := townOf(t, 42, TownVillage, 0, nil).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
