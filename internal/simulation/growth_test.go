// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// Experience moves the level a step at a time, each step further from the
// middle costing more, and stops at either end of the scale.
func TestGrowthMovesAlongTheScale(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullFeelingsTown(t, 42)
	b := c.town
	if stepCost(5, 1) != 12 || stepCost(6, 1) != 18 || stepCost(5, -1) != 12 || stepCost(4, -1) != 18 {
		t.Fatal(stepCost(5, 1), stepCost(6, 1))
	}
	// The player starts where the seed put them; start them in the middle,
	// where the steps below are the ones described.
	withTraits(b, player, func(e *SpatialEntity) {
		e.Outgoing, e.OutgoingStart, e.Leaning, e.Grown = middleOutgoing, middleOutgoing, 0, 0
	})
	level := func() (int, int, int) { e := b.Entities[player]; return e.Outgoing, e.Leaning, e.Grown }
	b.lean(player, 11)
	if c, l, g := level(); c != 5 || l != 11 || g != 0 {
		t.Fatal(c, l, g)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected experience short of a step")
	}
	b.lean(player, 3)
	if c, l, g := level(); c != 6 || l != 2 || g != 1 {
		t.Fatal(c, l, g)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected a grown player")
	}
	// Experience the other way first cancels what was gained, then moves back.
	// Back toward the middle is the cheaper step: 6 to 5 costs 6.
	b.lean(player, -2-12)
	if c, l, g := level(); c != 5 || l != -6 || g != 0 {
		t.Fatal(c, l, g)
	}
	b.lean(player, -12)
	if c, _, g := level(); c != 4 || g != -1 {
		t.Fatal(c, g)
	}
	// At the ends of the scale, experience toward them stops adding up.
	b.lean(player, -1000)
	if c, l, _ := level(); c != 1 || l != 0 {
		t.Fatal(c, l)
	}
	b.lean(player, 2000)
	if c, l, _ := level(); c != maxOutgoing || l != 0 {
		t.Fatal(c, l)
	}
	if !restores(t, b, c) {
		t.Fatal("rejected a fully outgoing player")
	}
	// Saves check the level against the start and the experience against the step.
	for _, damage := range []func(*SpatialEntity){
		func(e *SpatialEntity) { e.Grown-- },
		func(e *SpatialEntity) { e.Leaning = 1 },
		func(e *SpatialEntity) { e.Outgoing, e.Grown, e.Leaning = 5, 0, 12 },
		func(e *SpatialEntity) { e.Outgoing, e.Grown, e.Leaning = 5, 0, -12 },
	} {
		bad := *b
		bad.Entities = map[string]SpatialEntity{}
		for id, x := range b.Entities {
			bad.Entities[id] = x
		}
		x := bad.Entities[player]
		damage(&x)
		bad.Entities[player] = x
		if restores(t, &bad, c) {
			t.Fatal("restored impossible growth", x.Outgoing, x.Leaning, x.Grown)
		}
	}
	// The workers have a level too, and it moves like anyone's.
	baker := workerID(t, b, 0)
	toward := 50
	if b.Entities[baker].Outgoing >= 10 {
		toward = -50 // As outgoing as anyone gets: they can only lean the other way.
	}
	b.lean(baker, toward)
	if e := b.Entities[baker]; e.Outgoing == 0 || (e.Leaning == 0 && e.Grown == 0) {
		t.Fatal(e.Leaning, e.Outgoing, e.Grown)
	}
}
