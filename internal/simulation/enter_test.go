// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Going in is going into the workplace as into any shop: from its doorstep
// one turn takes the player through its door onto its floor, and from up
// the street it's a walk there first. Someone already inside is told so,
// residents as well as the player.
func TestEnterTheTownTakesTheOrdinarySteps(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	const player = "town/player"
	moveTo(c.town, player, tableSide(t, c.town)) // Up the street, away from the workplace's doorstep.
	if r := c.Submit(player, spatialProposal(c, "far", ActionEnter, ActionArgs{})); r.Status != "accepted" || !r.ContinueWalk || c.town.inPlace(c.town.Entities[player].Placement.Cell, c.town.InteriorID) {
		t.Fatal("going in from up the street isn't a walk there", r)
	}
	moveTo(c.town, player, Placement{Cell: c.town.workplaceDoorstep()})
	start := c.clock.Tick()
	if r := c.Submit(player, spatialProposal(c, "in", ActionEnter, ActionArgs{})); r.Status != "accepted" || !c.town.inPlace(c.town.Entities[player].Placement.Cell, c.town.InteriorID) || c.clock.Tick() != start+1 {
		t.Fatal(r, c.town.Entities[player].Placement.Cell)
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "again", ActionEnter, ActionArgs{})); r.Code != "already_in_state" {
		t.Fatal(r)
	}
	baker := workerID(t, c.town, 0)
	moveTo(c.town, baker, Placement{Cell: c.town.PrepCell})
	if r := submitUnchanged(t, c, baker, spatialProposal(c, "baker", ActionEnter, ActionArgs{})); r.Code != "already_in_state" {
		t.Fatal(r)
	}
}
