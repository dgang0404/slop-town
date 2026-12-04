// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
	"strings"
	"testing"
)

// A sized town's street runs south past the corner, a home on each side of
// every row, each with a numbered front door; the seed names the street and
// decides who lives where.
func TestHomesOnTheStreet(t *testing.T) {
	c := townOf(t, 42, TownTown, 0, nil)
	b := c.bakery
	homes := len(b.Homes)
	if b.ContentVersion != latestContentVersion || len(b.Cells) != bakeryHeight+(homes+1)/2 || b.StreetName() == "" {
		t.Fatal(b.ContentVersion, len(b.Cells), b.Street)
	}
	numbers := map[int]bool{}
	for i, h := range b.Homes {
		id := h.Owner
		door := b.Entities[h.Door] // Named for the family (readable.go).
		if numbers[h.Number] || h.Number < 1 || h.Number > homes+1 || door.Kind != Door || door.Open ||
			door.Name != b.doorName(&b.Homes[i]) || !strings.HasSuffix(door.Name, "door") && !strings.Contains(door.Name, " door at number ") ||
			(door.Placement.Cell.X == westPlots) != (h.Number%2 == 1) ||
			h.Outside.Y != door.Placement.Cell.Y || !b.isFloorCell(h.Outside) || !b.isFloorCell(door.Placement.Cell) {
			t.Fatal(id, h, door)
		}
		numbers[h.Number] = true
		if want := fmt.Sprint(h.Number, " ", b.StreetName()); b.Address(id) != want {
			t.Fatal(b.Address(id), want)
		}
	}
	// The same seed lays the same street; others, others.
	again := townOf(t, 42, TownTown, 0, nil).bakery
	differs := false
	for seed := int64(43); seed < 48; seed++ {
		other := townOf(t, seed, TownTown, 0, nil).bakery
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
	const player = "bakery/player"
	c := townOf(t, 42, TownCustom, 9, nil)
	b := c.bakery
	h := b.Homes[0]
	moveTo(b, player, Placement{Cell: h.Outside})
	scene, err := (State{Clock: c.clock, Bakery: b}).Scene(c.scope, player)
	if err != nil || !strings.Contains(scene.Text, "closed "+b.Entities[h.Door].Name) {
		t.Fatal(scene.Text, err)
	}
	if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, ActionArgs{Target: h.Door})); r.Status == "accepted" || r.Message != "The "+b.Entities[h.Door].Name+" is locked." {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "knock", ActionKnock, ActionArgs{Target: h.Door})); r.Status != "accepted" {
		t.Fatal(r)
	}
	// The street joins the corner: the player walks back up it to the bakery.
	for i := range 20 {
		if c.bakery.Entities[player].Placement.Cell.Y < bakeryHeight {
			break
		}
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("north-", i), ActionMove, ActionArgs{Direction: North})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if c.bakery.Entities[player].Placement.Cell.Y >= bakeryHeight {
		t.Fatal("the street doesn't reach the corner")
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("doesn't restore after a walk")
	}
}

// A pack can name the streets; a tampered street is rejected; a town made at
// the first step keeps its one short street.
func TestBrokenStreetIsRejected(t *testing.T) {
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"lanes", 1}, StreetNames: &ListEdit[NameEntry]{Mode: ListReplace, Entries: []NameEntry{{"gin-lane", "Gin Lane"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if b := townOf(t, 42, TownVillage, 0, lists).bakery; b.StreetName() != "Gin Lane" {
		t.Fatal(b.StreetName())
	}
	for name, breakIt := range map[string]func(*Bakery){
		"no street name": func(b *Bakery) { b.Street = "" },
		"unknown street": func(b *Bakery) { b.Street = "nowhere-road" },
		"extra row":      func(b *Bakery) { b.Cells = append(b.Cells, b.streetRow()) },
		"short row":      func(b *Bakery) { b.Cells[len(b.Cells)-1] = b.Cells[len(b.Cells)-1][:3] },
		"same number":    func(b *Bakery) { b.Homes[1].Number = b.Homes[0].Number },
		"hole in a wall": func(b *Bakery) { b.Cells[bakeryHeight][3].Wall = false },
		"door moved": func(b *Bakery) {
			d := b.Entities[b.Homes[0].Door]
			d.Placement.Cell.X = streetWalk
			b.Entities[b.Homes[0].Door] = d
		},
		"door renamed": func(b *Bakery) {
			d := b.Entities[b.Homes[0].Door]
			d.Name = "door"
			b.Entities[b.Homes[0].Door] = d
		},
	} {
		b := townOf(t, 42, TownVillage, 0, nil).bakery
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
	// A town from the first step: the townsfolk's homes have no doors yet.
	c, err := (BakerySetup{Practice: true, SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, Town: TownVillage, BusinessesChosen: true, beforeFamilies: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.bakery
	b.ContentVersion, b.Street, b.Cells = townVersion, "", b.Cells[:bakeryHeight]
	delete(b.Entities, "bakery/prep-bench") // Benches came later (everyday.go).
	for i := range b.Homes {
		delete(b.Entities, b.Homes[i].Door)
		b.Homes[i].Door, b.Homes[i].Number, b.Homes[i].Outside = "", 0, b.Entities["bakery/player"].Placement.Cell
	}
	if err := b.Validate(); err != nil {
		t.Fatal("a first-step town was rejected", err)
	}
}
