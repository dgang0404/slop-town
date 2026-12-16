// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// The workplace has a floor of its own, drawn by the seed: walled, every
// square reachable from its door, its bench and crate on it, and its door
// on the street like a shop's. Different seeds draw different rooms.
func TestTheWorkplaceHasItsOwnFloor(t *testing.T) {
	t.Parallel()
	shapes := map[string]bool{}
	for seed := range int64(8) {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		bz := b.workplaceEntry()
		if bz == nil || !b.isWorkplace(bz) || b.validWorkplaceFloor(bz) != nil {
			t.Fatal(seed, "no valid workplace entry")
		}
		crate := b.Entities[b.supplyHolderID()].Placement.Cell
		if b.PrepCell.FloorID != bz.FloorID || crate.FloorID != bz.FloorID || !b.inPlace(b.frontCell(), b.InteriorID) || !b.inPlace(b.workplaceDoorstep(), b.StreetID) {
			t.Fatal(seed, b.PrepCell, crate, b.frontCell(), b.workplaceDoorstep())
		}
		shapes[fmt.Sprint(len(bz.Cells), "x", len(bz.Cells[0]), bz.Entry, b.PrepCell)] = true
	}
	if len(shapes) < 3 {
		t.Fatal("the seed hardly changes the workplace's room", shapes)
	}
}

// walkInTo takes someone to the workplace's door, in, and across its floor
// to a square, a turn at a time; the town carries on meanwhile.
func walkInTo(t *testing.T, c *Coordinator, id string, to CellPosition) {
	t.Helper()
	moveTo(c.town, id, Placement{Cell: c.town.workplaceDoorstep()})
	if r := c.Submit(id, spatialProposal(c, fmt.Sprint("in-", c.clock.Tick()), ActionGoInto, ActionArgs{Target: c.town.InteriorID})); r.Status != "accepted" {
		t.Fatal(r)
	}
	for step := 0; c.town.Entities[id].Placement.Cell != to; step++ {
		if step == 30 {
			t.Fatal("never reached", to)
		}
		_, dir, ok := c.town.routeStep(c.town.Entities[id].Placement.Cell, func(at CellPosition) bool { return at == to })
		if !ok {
			t.Fatal("no way to", to)
		}
		if r := c.Submit(id, spatialProposal(c, fmt.Sprint("step-", c.clock.Tick()), ActionMove, ActionArgs{Direction: dir})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
}

// retiredWithTheCorner marks a test of the old corner room's own things:
// its street door and the sight and sound round it, its crate and spoon.
// The workplace has its own floor now, and they go with the crate and spoon
// in part 5 (full-town-cleanup.md, step 3), as the owner asked.
func retiredWithTheCorner(t *testing.T) {
	t.Helper()
	t.Skip("the corner room's door, crate and spoon: retired with them in part 5 (full-town-cleanup.md, step 3)")
}
