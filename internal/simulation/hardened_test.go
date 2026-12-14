// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// In a town with death, each death heard of lowers mood a step less than the
// last, from each person's own first fall (death_hits.go), three times at most; a town without death never hardens anyone.
func TestHardenedByTragedy(t *testing.T) {
	t.Parallel()
	c := mysteryTown(t, 1)
	b := c.town
	a, o := unrelated(t, b)
	natures(b, a, 5, 5, 5, 5)
	withTraits(b, a, func(e *SpatialEntity) {
		e.Affection, e.AffectionFade = map[string]int{o: likedLevel}, map[string]int{o: b.affectionStep()}
		e.Mood, e.MoodFade = maxMood, b.moodStep()
	})
	var drops []int
	for n := range 4 {
		before := b.Entities[a].Mood
		b.advanceGroupFeelings([]Event{{Sequence: uint64(100 + n), Tick: 600, Kind: "body_found", ActorID: o}})
		drops = append(drops, before-b.Entities[a].Mood)
		withTraits(b, a, func(e *SpatialEntity) { e.Mood, e.MoodFade = maxMood, b.moodStep() })
	}
	first := b.deathSteps(a, o, false) // Each person's own fall (death_hits.go).
	if first < 2 || drops[0] != first || drops[1] != first-1 || drops[2] != max(first-2, 0) || drops[3] != max(first-3, 0) || b.HardenedOf(a) != maxHardened {
		t.Fatal("drops", drops, "hardened", b.HardenedOf(a))
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Hardened = maxHardened + 1 })
	if b.Validate() == nil {
		t.Fatal("hardened past the limit was accepted")
	}

	plain := townWith(t, 1, TownTown, 0, -1, nil).town
	p, q := unrelated(t, plain)
	for range 2 {
		withTraits(plain, p, func(e *SpatialEntity) { e.Mood, e.MoodFade, e.Nerves = maxMood, 0, 5 })
		plain.advanceGroupFeelings([]Event{{Sequence: 100, Tick: 600, Kind: "body_found", ActorID: q}})
		if plain.Entities[p].Mood != maxMood-plain.deathSteps(p, q, false) || plain.HardenedOf(p) != 0 {
			t.Fatal("a town without death hardened someone", plain.Entities[p].Mood, plain.HardenedOf(p))
		}
	}
	withTraits(plain, p, func(e *SpatialEntity) { e.Hardened = 1 })
	if plain.Validate() == nil {
		t.Fatal("hardening in a town without death was accepted")
	}
}
