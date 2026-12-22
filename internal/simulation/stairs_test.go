// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// A stair joins the street to an upstairs room: going up and down is a step
// like any other, there are no stairs where there are none, a walk finds its
// way through the stair, and a save keeps it and checks it.
func TestStairsJoinTwoFloors(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	goOutOfDoors(t, c)
	b := c.town
	foot := b.Entities[player].Placement.Cell // On the street, at the home's door.
	var head CellPosition                     // A square upstairs: here, a room of the player's home.
	for y, row := range b.Home.Cells {
		for x, cell := range row {
			if at := (CellPosition{FloorID: b.Home.FloorID, X: x, Y: y}); !cell.Wall && at != b.Home.Entry && head == (CellPosition{}) {
				head = at
			}
		}
	}
	if err := b.addStair(foot, CellPosition{FloorID: foot.FloorID, X: foot.X, Y: foot.Y + 1}); err == nil {
		t.Fatal("a stair on one floor")
	}
	if err := b.addStair(foot, head); err != nil {
		t.Fatal(err)
	}
	if menu, err := c.AvailableActions(player); err != nil || !slices.Contains(menu, ActionOption{ActionMove, ActionArgs{Direction: Up}}) || slices.Contains(menu, ActionOption{ActionMove, ActionArgs{Direction: Down}}) {
		t.Fatal("going up isn't offered at the foot", err)
	}
	if r := submitUnchanged(t, c, player, spatialProposal(c, "down", ActionMove, ActionArgs{Direction: Down})); r.Message != "There are no stairs here." {
		t.Fatal(r)
	}
	if r := c.Submit(player, spatialProposal(c, "up", ActionMove, ActionArgs{Direction: Up})); r.Status != "accepted" || !c.town.saidAs("spatial-stairs-up", r.Message) || c.town.Entities[player].Placement.Cell != head {
		t.Fatal(r)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected a save with a stair")
	}
	if r := c.Submit(player, spatialProposal(c, "down", ActionMove, ActionArgs{Direction: Down})); r.Status != "accepted" || !c.town.saidAs("spatial-stairs-down", r.Message) || c.town.Entities[player].Placement.Cell != foot {
		t.Fatal(r)
	}
	// From up the street, a walk upstairs goes along the street and up.
	b = c.town
	from, _ := b.stepFrom(foot, North)
	if next, dir, ok := b.routeStep(from, func(at CellPosition) bool { return at == head }); !ok || dir != South || next != foot {
		t.Fatal("no way upstairs from up the street", next, dir, ok)
	}
	if _, dir, ok := b.routeStep(foot, func(at CellPosition) bool { return at == head }); !ok || dir != Up {
		t.Fatal("the walk doesn't go up the stair", dir, ok)
	}
	// A stair whose ends share a floor is refused on loading.
	b.Stairs[0].Head = CellPosition{FloorID: foot.FloorID, X: foot.X, Y: foot.Y - 1}
	if restores(t, b, c) {
		t.Fatal("accepted a stair on one floor")
	}
}
