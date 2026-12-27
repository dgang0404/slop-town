// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// How far someone walks before tiring goes by their level: about 40 steps at
// the bottom, 60 in the middle, as before there were levels, and 100 at the
// top. Strength helps with the start, and only walking with the rest.
func TestTheWalkingLevel(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	last := 0
	for level := 1; level <= maxWalking; level++ {
		steps := fatigueLimit * b.stridesOf(SpatialEntity{Kind: Actor, Walking: level})
		if steps <= last {
			t.Error("level", level, "walks", steps, "after", last)
		}
		if want := map[int]int{1: 40, middleWalking: 60, maxWalking: 100}[level]; want != 0 && steps != want {
			t.Error("level", level, "walks", steps, "not", want)
		}
		last = steps
	}
	if old := b.stridesOf(SpatialEntity{Kind: Actor}); old != b.stridesPerLevel() {
		t.Error("a save from before the level tires after", old)
	}
	seen := map[int]int{}
	for n := 1; n <= b.townsfolkCount(); n++ {
		seen[b.Entities[b.TownsfolkID(n)].Walking]++
	}
	if len(seen) < 4 || seen[0] > 0 {
		t.Error("townsfolk start alike:", seen)
	}
	if b.startingWalking("x", 10) <= b.startingWalking("x", 5) || b.startingWalking("x", 1) != b.startingWalking("x", 5) {
		t.Error("strength doesn't count at the start")
	}

	// Walked out and rested, day after day.
	id := b.TownsfolkID(1)
	e := b.Entities[id]
	e.Walking, e.WalkingPractice, e.WalkingTick, e.Strength = middleWalking, 0, 0, 3
	walkOut := func(cells uint32, fatigue int) bool {
		b.now += 24 * 60
		e.WalkedCells, e.Fatigue = cells, fatigue
		return b.restLegs(&e)
	}
	if walkOut(0b11, fatigueLimit) || walkOut(0b1111, fatigueLimit-1) || e.WalkingPractice != 0 {
		t.Error("pacing two squares, or a stroll, counts")
	}
	days := 0
	for ; e.Walking == middleWalking && days < 50; days++ {
		if !walkOut(0b1111, fatigueLimit) {
			t.Fatal("a long walk isn't practice")
		}
	}
	if days != b.sessionsFor(middleWalking) || e.Walking != middleWalking+1 || e.EnduranceBouts != 0 || e.Strength != 3 {
		t.Error("after", days, "long walks", e.Walking, e.EnduranceBouts, e.Strength)
	}
	for range 200 {
		walkOut(0b1111, fatigueLimit)
	}
	if e.Walking != maxWalking {
		t.Error("never gets to the top:", e.Walking)
	}
	e.Fatigue, e.WalkedCells = 0, 0
	b.Entities[id] = e
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
	e.Walking = maxWalking + 1
	b.Entities[id] = e
	if b.Validate() == nil {
		t.Error("a level past the top is let through")
	}
}
