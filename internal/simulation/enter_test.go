// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestEnterTheTownTakesTheOrdinarySteps(t *testing.T) {
	t.Parallel()
	newTown := func() *Coordinator {
		t.Helper()
		c, err := (TownSetup{Practice: true}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	const player, door = "town/player", "town/door"
	c := newTown()
	enter := func(id string) Result {
		return c.Submit(player, spatialProposal(c, id, ActionEnter, ActionArgs{}))
	}
	// A closed door turns the request away without spending a turn.
	if r := submitUnchanged(t, c, player, spatialProposal(c, "closed", ActionEnter, ActionArgs{})); r.Status != "rejected" || r.Message != "The "+doorName(c.town)+" is closed." {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, ActionArgs{Target: door})); r.Status != "accepted" {
		t.Fatal(r)
	}
	doorway := c.town.Entities[door].Placement.Cell
	r := enter("in")
	if r.Status != "accepted" || !r.ContinueWalk || r.SelectedTarget != door || c.town.Entities[player].Placement.Cell != doorway || c.clock.Tick() != 2 {
		t.Fatal(r, c.town.Entities[player].Placement.Cell)
	}
	r = enter("in-2")
	at := c.town.Entities[player].Placement.Cell
	if r.Status != "accepted" || r.ContinueWalk || at == doorway || c.town.Cells[at.Y][at.X].SpaceID != c.town.InteriorID || c.clock.Tick() != 3 {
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
	if got := walked.town.Entities[player].Placement.Cell; got != at || walked.clock.Tick() != c.clock.Tick() {
		t.Fatal(got, at)
	}
}

func TestEnterNeedsToBeAtTheDoor(t *testing.T) {
	t.Parallel()
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	const player, baker = "town/player", "town/baker"
	if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, ActionArgs{Target: "town/door"})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "west", ActionMove, ActionArgs{Direction: West})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "far", ActionEnter, ActionArgs{})); r.Message != "You need to be at the "+doorName(c.town)+" to go in." {
		t.Fatal(r)
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "named", ActionEnter, ActionArgs{Target: "town/door"})); r.Status != "rejected" {
		t.Fatal(r)
	}
	// Residents follow the same rules. A baker in the room is already inside.
	inside := c.town.Entities[baker]
	inside.Placement.Cell = c.town.PrepCell
	c.town.Entities[baker] = inside
	if r := submitUnchanged(t, c, baker, spatialProposal(c, "baker", ActionEnter, ActionArgs{})); r.Message != "You are already inside the bakery." {
		t.Fatal(r)
	}
}
