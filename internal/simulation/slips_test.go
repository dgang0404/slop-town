// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A lie is the liar's charm and intellect against the listener's perception,
// and easier to read on a face they know well. Nobody is never caught.
func TestALieAgainstAListener(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, liar := unrelated(t, b)
	caught := func(skill, perception, liking int) (n int) {
		withTraits(b, liar, func(e *SpatialEntity) { e.Charm, e.Intellect = skill, skill })
		withTraits(b, a, func(e *SpatialEntity) {
			e.Perception, e.Affection, e.AffectionFade = perception, nil, nil
			if liking > 0 {
				e.Affection, e.AffectionFade = map[string]int{liar: liking}, map[string]int{liar: b.affectionStep()}
			}
		})
		for seq := range uint64(1000) {
			if b.catchesLie(a, liar, seq) {
				n++
			}
		}
		return n
	}
	clumsy, middling, smooth := caught(1, 5, 0), caught(5, 5, 0), caught(10, 5, 0)
	sharp, fond := caught(5, 10, 0), caught(5, 5, likedLevel)
	if !(clumsy > middling && middling > smooth && smooth > 0 && sharp > middling && fond > middling) {
		t.Fatal("caught of 1000: clumsy", clumsy, "middling", middling, "smooth", smooth, "to a sharp eye", sharp, "to a friend", fond)
	}
}
