// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// Passers-by are caught by a perception roll: sharper senses catch more,
// and someone known, or dear, is easier to catch than a stranger.
func TestPassersByCaughtByPerception(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	someone := b.TownsfolkID(1)
	caught := func(perception int, known bool) int {
		e := b.Entities[player]
		e.Perception, e.KnownBefore = perception, nil
		if known {
			e.KnownBefore = []string{someone}
		}
		b.Entities[player] = e
		n := 0
		for tick := range int64(400) {
			if b.catchesPasser(player, someone, tick) {
				n++
			}
		}
		return n
	}
	dull, keen, known := caught(2, false), caught(8, false), caught(2, true)
	if dull == 0 || dull >= keen || dull >= known || keen == 400 {
		t.Fatal("caught: dull", dull, "keen", keen, "known", known, "of 400")
	}
	if caught(maxPerception, false) != 400 {
		t.Fatal("the sharpest eyes miss someone")
	}
}
