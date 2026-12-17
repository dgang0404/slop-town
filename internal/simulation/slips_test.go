// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// Charm and intellect make a lie slip less often; at twenty between them it
// never does.
func TestTellingALieWell(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	liar := b.TownsfolkID(1)
	count := func(charm, intellect int) int {
		withTraits(b, liar, func(e *SpatialEntity) { e.Charm, e.Intellect = charm, intellect })
		n := 0
		for seq := range uint64(200) {
			if b.slips(liar, seq) {
				n++
			}
		}
		return n
	}
	clumsy, middling, smooth, perfect := count(1, 1), count(5, 5), count(8, 8), count(10, 10)
	if clumsy < 160 || middling < 70 || middling > 130 || smooth > 60 || perfect != 0 {
		t.Fatal("slips out of 200:", clumsy, middling, smooth, perfect)
	}
}

// A slip is seen by someone sharp-eyed enough, and more easily by someone who
// knows or likes the liar.
func TestSpottingASlip(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, liar := unrelated(t, b)
	withTraits(b, a, func(e *SpatialEntity) { e.Perception, e.Affection, e.AffectionFade, e.KnownBefore = 5, nil, nil, nil })
	if b.recognizes(a, liar) {
		t.Skip("they know each other")
	}
	if b.spots(a, liar) {
		t.Fatal("a stranger's slip was read at perception 5")
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Perception = spotLevel })
	if !b.spots(a, liar) {
		t.Fatal("sharp eyes missed it")
	}
	withTraits(b, a, func(e *SpatialEntity) {
		e.Perception, e.Affection, e.AffectionFade = 5, map[string]int{liar: likedLevel}, map[string]int{liar: b.affectionStep()}
	})
	if !b.spots(a, liar) {
		t.Fatal("someone who likes the liar missed it at perception 5")
	}
}
