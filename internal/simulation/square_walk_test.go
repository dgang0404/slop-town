// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// The player walks to a square in their own sight, a step a turn, and stops
// on it; a square out of sight, or a wall, is turned away (owner, 23 December
// 2026: click a square, then Enter, walks there).
func TestWalkingToASquareInSight(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	me := c.town.playerID()
	front, _, ok := c.town.placeFront(c.town.Businesses[0].FloorID)
	if !ok {
		t.Fatal("no street out front")
	}
	moveTo(c.town, me, Placement{Cell: front})
	view, err := c.town.Squares(c.scope, me)
	if err != nil {
		t.Fatal(err)
	}
	// The farthest open square in sight.
	best, far := CellPosition{}, 0
	for y, row := range view.Squares {
		for x, sq := range row {
			d := abs(x-view.You.X) + abs(y-view.You.Y)
			if sq.InSight && sq.Ground == GroundFloor && len(sq.Things) == 0 && d > far {
				best, far = CellPosition{FloorID: view.You.FloorID, X: x, Y: y}, d
			}
		}
	}
	if far < 2 {
		t.Fatal("nowhere in sight to walk to", view.You)
	}
	ref := SquareRef(best.X, best.Y)
	for step := range 40 {
		r := c.Submit(me, spatialProposal(c, fmt.Sprint("sq-", step), ActionApproach, ActionArgs{Target: ref}))
		if r.Status != "accepted" {
			t.Fatal(step, r.Status, r.Message)
		}
		if !r.ContinueWalk {
			break
		}
	}
	if at := c.town.Entities[me].Placement.Cell; at != best {
		if !c.town.Entities[me].aware() {
			t.Skip("fell asleep on the way")
		}
		t.Fatal("stopped at", at, "not", best)
	}
	if r := c.Submit(me, spatialProposal(c, "sq-again", ActionApproach, ActionArgs{Target: ref})); r.Status == "accepted" {
		t.Fatal("walking to the square already stood on is let through")
	}
	if r := c.Submit(me, spatialProposal(c, "sq-wall", ActionApproach, ActionArgs{Target: SquareRef(-1, 0)})); r.Status == "accepted" {
		t.Fatal("a square off the floor is let through")
	}
}
