// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestEnterTheBakeryTakesTheOrdinarySteps(t *testing.T) {
	newTown := func() *Coordinator {
		t.Helper()
		c, err := (BakerySetup{Practice: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	const player, door = "bakery/player", "bakery/door"
	c := newTown()
	enter := func(id string) Result {
		return c.Submit(player, spatialProposal(c, id, ActionEnter, ActionArgs{}))
	}
	// A closed door turns the request away without spending a turn.
	if r := submitUnchanged(t, c, player, spatialProposal(c, "closed", ActionEnter, ActionArgs{})); r.Status != "rejected" || r.Message != "The bakery door is closed." {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, ActionArgs{Target: door})); r.Status != "accepted" {
		t.Fatal(r)
	}
	doorway := c.bakery.Entities[door].Placement.Cell
	r := enter("in")
	if r.Status != "accepted" || !r.ContinueWalk || r.SelectedTarget != door || c.bakery.Entities[player].Placement.Cell != doorway || c.clock.Tick() != 2 {
		t.Fatal(r, c.bakery.Entities[player].Placement.Cell)
	}
	r = enter("in-2")
	at := c.bakery.Entities[player].Placement.Cell
	if r.Status != "accepted" || r.ContinueWalk || at == doorway || c.bakery.Cells[at.Y][at.X].SpaceID != c.bakery.InteriorID || c.clock.Tick() != 3 {
		t.Fatal(r, at)
	}
	if r = submitUnchanged(t, c, player, spatialProposal(c, "again", ActionEnter, ActionArgs{})); r.Message != "You are already inside the bakery." {
		t.Fatal(r)
	}

	// Walking east twice reaches the same square on the same turn.
	walked := newTown()
	for i, p := range []Proposal{
		spatialProposal(walked, "open", ActionOpen, ActionArgs{Target: door}),
		spatialProposal(walked, "east", ActionMove, ActionArgs{Direction: East}),
		spatialProposal(walked, "east-2", ActionMove, ActionArgs{Direction: East}),
	} {
		if r := walked.Submit(player, p); r.Status != "accepted" {
			t.Fatal(i, r)
		}
	}
	if got := walked.bakery.Entities[player].Placement.Cell; got != at || walked.clock.Tick() != c.clock.Tick() {
		t.Fatal(got, at)
	}
}

func TestEnterNeedsToBeAtTheDoor(t *testing.T) {
	c, err := (BakerySetup{Practice: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	const player, baker = "bakery/player", "bakery/baker"
	if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, ActionArgs{Target: "bakery/door"})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "west", ActionMove, ActionArgs{Direction: West})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "far", ActionEnter, ActionArgs{})); r.Message != "You need to be at the bakery door to go in." {
		t.Fatal(r)
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "named", ActionEnter, ActionArgs{Target: "bakery/door"})); r.Status != "rejected" {
		t.Fatal(r)
	}
	// Residents follow the same rules. A baker in the room is already inside.
	inside := c.bakery.Entities[baker]
	inside.Placement.Cell = c.bakery.PrepCell
	c.bakery.Entities[baker] = inside
	if r := submitUnchanged(t, c, baker, spatialProposal(c, "baker", ActionEnter, ActionArgs{})); r.Message != "You are already inside the bakery." {
		t.Fatal(r)
	}
}
