// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Walking practice in a full town: walking until your legs are tired, over
// at least four squares anywhere in town, and then sitting down earns a
// bout; two bouts and the first step after a rest is free. Pacing between
// two squares earns nothing.
func TestWalkingPractice(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	player := c.town.playerID()
	withTraits(c.town, player, func(e *SpatialEntity) { e.Walking = 0 }) // A save from before the walking level.
	line := walkLine(t, c)                                               // Three open squares from the workplace's doorstep, and back.
	submit := func(action ActionKind, dir Direction) Result {
		t.Helper()
		r := c.Submit(player, spatialProposal(c, fmt.Sprint(c.clock.Tick()+1), action, ActionArgs{Direction: dir}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		return r
	}
	rest := func(want int) {
		t.Helper()
		submit(ActionRest, "")
		if actor := c.town.Entities[player]; actor.EnduranceBouts != want || actor.WalkedCells != 0 || actor.Fatigue != 0 || !actor.Seated {
			t.Fatalf("after rest: %+v", actor)
		}
	}
	// walk goes round in the given directions until the legs are tired.
	walk := func(round []Direction, trained bool) {
		t.Helper()
		for step := 0; c.town.Entities[player].Fatigue < fatigueLimit; step++ {
			if step > 200 {
				t.Fatal("never tired")
			}
			r := submit(ActionMove, round[step%len(round)])
			actor := c.town.Entities[player]
			if step == 0 && trained && (actor.Fatigue != 0 || actor.Strides != 0) {
				t.Fatalf("a trained walker's first step cost something: %+v", actor)
			}
			if tired := feelsIt(c.town, r.Observation.Text, TiredLegs); tired != (actor.Fatigue == fatigueLimit) {
				t.Fatalf("step %d at fatigue %d: %s", step, actor.Fatigue, r.Observation.Text)
			}
		}
	}
	walk([]Direction{line[0], line[3]}, false)
	rest(0) // Two squares, back and forth.
	for bout := 1; bout <= 3; bout++ {
		walk(line, bout == 3) // Four squares.
		rest(min(bout, trainedBouts))
		rest(min(bout, trainedBouts)) // Sitting again earns no more.
	}
	practice := 0
	for _, e := range c.History() {
		if e.ActorID == player && e.Payload.EndurancePractice {
			practice++
		}
	}
	if practice != trainedBouts {
		t.Fatalf("got %d practice events", practice)
	}
}

func TestInvalidWalkingPractice(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	id := c.town.playerID()
	here := walkingCell(c.town.Entities[id].Placement.Cell)
	restore := func(bouts, fatigue int, cells uint32) error {
		actor := c.town.Entities[id]
		actor.Walking, actor.EnduranceBouts, actor.Fatigue, actor.WalkedCells = 0, bouts, fatigue, cells
		c.town.Entities[id] = actor
		data, err := c.town.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		_, err = RestoreTown(data, c.scope.WorldID, c.clock)
		return err
	}
	if err := restore(trainedBouts, 0, 0); err != nil {
		t.Fatal("refused a trained walker:", err)
	}
	if err := restore(0, fatigueLimit, here); err != nil {
		t.Fatal("refused a tired walker who has stood here:", err)
	}
	for _, tc := range []struct {
		bouts, fatigue int
		cells          uint32
	}{
		{trainedBouts + 1, 0, 0}, {-1, 0, 0}, // more bouts than there are
		{0, 0, here},            // a route without walking
		{trainedBouts, 1, here}, // a trained walker keeps no route
		{1, 1, ^uint32(0)},      // more squares than steps since the rest
	} {
		if err := restore(tc.bouts, tc.fatigue, tc.cells); err == nil {
			t.Fatalf("accepted invalid practice %+v", tc)
		}
	}
}
