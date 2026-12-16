// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestWalkArrivalUsesTheSelectedVisibleDestination(t *testing.T) {
	t.Parallel()
	const prefix = "You walk toward the spoon.\nAnother sound."
	const message = prefix + "\nYou are within reach of the spoon."
	second := ObservedTarget{Ref: "second", Name: "spoon"}
	r := Result{Message: message, SelectedTarget: second.Ref,
		Observation: Observation{Targets: []ObservedTarget{{Ref: "first", Name: "spoon"}, second}}}
	if rest, reached := r.SplitWalkArrival(); rest != prefix || reached != second {
		t.Fatal(rest, reached)
	}
	// A namesake in the final view cannot stand in for the selected spoon.
	r.Observation.Targets = r.Observation.Targets[:1]
	if rest, reached := r.SplitWalkArrival(); rest != message || reached.Ref != "" {
		t.Fatal(rest, reached)
	}
}

func TestWalkInterruptedAtShopfront(t *testing.T) {
	retiredWithTheCorner(t)
	t.Parallel()
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	const player, target = "town/player", "town/object-1"
	// Put the destination across the street, beyond the workers' meeting.
	crate := c.town.Entities[target]
	crate.Placement.Cell.X, crate.Placement.Cell.Y = 0, 0
	c.town.Entities[target] = crate
	for i := range 2 {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint(i), ActionMove, ActionArgs{Direction: South}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	walk := func(id string) Result {
		return c.Submit(player, spatialProposal(c, id, ActionApproach, ActionArgs{Target: target}))
	}
	if r := walk("first"); !r.ContinueWalk {
		t.Fatal(r)
	}
	r := walk("meeting")
	at := c.town.Entities[player].Placement.Cell
	if r.Status != "accepted" || r.ContinueWalk || !regexp.MustCompile(`introduces (himself|herself|themselves) to you`).MatchString(r.Message) || !strings.Contains(r.Message, "pause your walk") || inReach(at, crate.Placement.Cell) || c.clock.Tick() != 4 {
		t.Fatalf("missed encounter: %+v, at %+v", r, at)
	}
	if r = walk("continue"); r.Status != "accepted" || !inReach(c.town.Entities[player].Placement.Cell, crate.Placement.Cell) || c.clock.Tick() != 5 {
		t.Fatal(r)
	}
}

// Someone walked toward who goes out of sight ends the walk: the walker
// loses sight of them rather than following them in.
func TestWalkStopsOnLosingSight(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Given: []GivenPerson{{Key: "friend"}}}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	const player = "town/player"
	friend := b.GivenID("friend")
	// The friend stands down the street, in sight but well out of reach.
	at := b.Entities[player].Placement.Cell
	placed := false
	for d := 4; d <= 8 && !placed; d++ {
		for _, step := range [][2]int{{d, 0}, {-d, 0}, {0, d}, {0, -d}} {
			cell := CellPosition{FloorID: at.FloorID, X: at.X + step[0], Y: at.Y + step[1]}
			if placed || !b.isFloorCell(cell) {
				continue
			}
			moveTo(b, friend, Placement{Cell: cell})
			view, err := b.Observe(c.scope, player)
			placed = err == nil && view.hasTarget(friend)
		}
	}
	if !placed {
		t.Fatal("nowhere down the street in sight")
	}
	withTraits(b, friend, func(e *SpatialEntity) { e.PausedUntil = c.clock.Tick() + 60 }) // Stays put while the walk starts.
	r := c.Submit(player, spatialProposal(c, "start", ActionApproach, ActionArgs{Target: friend}))
	if r.Status != "accepted" || !r.ContinueWalk {
		t.Fatal("the walk didn't start:", r)
	}
	// Then they go into a shop, out of sight.
	shop := b.Businesses[0]
	moveTo(c.town, friend, Placement{Cell: shop.Entry})
	tick := c.clock.Tick()
	r = c.Submit(player, spatialProposal(c, "walk", ActionApproach, ActionArgs{Target: friend}))
	if r.ContinueWalk || r.Observation.hasTarget(friend) || (r.Status == "accepted" && !strings.Contains(r.Message, "lose sight")) || c.clock.Tick() > tick+1 {
		t.Fatal(r)
	}
}
