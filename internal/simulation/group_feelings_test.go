// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

func walkTo(t *testing.T, c *Coordinator, dirs ...Direction) {
	t.Helper()
	for i, d := range dirs {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("walk-", i), ActionMove, ActionArgs{Direction: d})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
}

// tableSide is an open square beside the street's table, for a test that
// only needs the table in sight and in reach, not the walk there.
func tableSide(t *testing.T, b *Town) Placement {
	t.Helper()
	spot, ok := b.tableSpot()
	if !ok {
		t.Fatal("the town has no street table")
	}
	for _, d := range []Direction{East, North, South, West} {
		at, _ := b.stepFrom(spot.Cell, d)
		if _, door := b.doorAt(at); b.isFloorCell(at) && !door && !b.frontDoorway(at) {
			return Placement{Cell: at}
		}
	}
	t.Fatal("no open square beside the table")
	return Placement{}
}

// goOutOfDoors takes the player out onto the street when they're at home,
// as on the first morning (varied layouts, piece 1c).
func goOutOfDoors(t *testing.T, c *Coordinator) {
	t.Helper()
	for step := 0; c.town.atHome(c.town.Entities["town/player"].Placement.Cell); step++ { // Down the stairs first, from a bedroom (upstairs.go).
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("out-of-doors-", step), ActionGoOut, ActionArgs{})); r.Status != "accepted" || step > 8 {
			t.Fatal(r)
		}
	}
}

// walkToTable walks the player to a square beside the street's table, a
// step at a time from wherever they are: the player starts on their
// workplace's doorstep, wherever the seed put it (varied layouts, piece 1).
func walkToTable(t *testing.T, c *Coordinator) {
	t.Helper()
	spot, ok := c.town.tableSpot()
	if !ok {
		t.Fatal("the town has no street table")
	}
	beside := func(at CellPosition) bool {
		return at.FloorID == spot.Cell.FloorID && manhattanDistance(at, spot.Cell) == 1
	}
	goOutOfDoors(t, c)
	for i := 0; !beside(c.town.Entities["town/player"].Placement.Cell); i++ {
		_, dir, ok := c.town.routeStep(c.town.Entities["town/player"].Placement.Cell, beside)
		if !ok || i > 400 {
			t.Fatal("no way to the table from", c.town.Entities["town/player"].Placement.Cell)
		}
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("to-table-", i), ActionMove, ActionArgs{Direction: dir})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
}

func restores(t *testing.T, b *Town, c *Coordinator) bool {
	t.Helper()
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = RestoreTown(data, "town", c.clock); err != nil {
		t.Log("restore:", err)
		return false
	}
	return true
}

// The two feelings cancel step for step, and both move readiness.
func TestEmbarrassedAndPleasedCancelAndMoveReadiness(t *testing.T) {
	t.Parallel()
	const clerk = "town/clerk"
	c := fullFeelingsTown(t, 42)
	b := c.town
	e := b.Entities[clerk]
	if got := feel(&e.Embarrassed, &e.EmbarrassedFade, &e.Pleased, &e.PleasedFade, 30, FeltEmbarrassed, FeltMoreEmbarrassed, FeltDimmed); got != FeltEmbarrassed {
		t.Fatal(got)
	}
	b.Entities[clerk] = e
	if b.readiness(clerk) != e.Outgoing-1 {
		t.Fatal(b.readiness(clerk))
	}
	if got := feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, 60, FeltPleased, FeltMorePleased, FeltEased); got != FeltEased || e.Embarrassed != 0 || e.Pleased != 0 || e.EmbarrassedFade != 0 {
		t.Fatal(got, e)
	}
	for range 4 {
		feel(&e.Pleased, &e.PleasedFade, &e.Embarrassed, &e.EmbarrassedFade, 60, FeltPleased, FeltMorePleased, FeltEased)
	}
	b.Entities[clerk] = e
	if e.Pleased != maxFeeling || b.readiness(clerk) != min(e.Outgoing+3, maxOutgoing) {
		t.Fatal(e.Pleased, b.readiness(clerk))
	}
	// Saves are checked: no feeling over 3, no fade longer than a step, and
	// never both at once.
	for _, damage := range []func(*SpatialEntity){
		func(e *SpatialEntity) { e.Pleased = 4 },
		func(e *SpatialEntity) { e.PleasedFade = b.mostPleasedStep() + 1 }, // Steps vary by person; none is longer.
		func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 1, 30 },
		func(e *SpatialEntity) { e.PleasedFade = 0 },
	} {
		bad := *b
		bad.Entities = map[string]SpatialEntity{}
		for id, x := range b.Entities {
			bad.Entities[id] = x
		}
		x := bad.Entities[clerk]
		damage(&x)
		bad.Entities[clerk] = x
		if restores(t, &bad, c) {
			t.Fatal("restored impossible feelings", x.Embarrassed, x.EmbarrassedFade, x.Pleased, x.PleasedFade)
		}
	}
	if !restores(t, b, c) {
		t.Fatal("rejected a pleased clerk")
	}
}
