// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// A knock or a thud wakes a light sleeper, never a heavy one, and a quieter
// sound wakes nobody.
func TestALoudSoundWakesALightSleeper(t *testing.T) {
	t.Parallel()
	b := townWith(t, 2, TownVillage, 0, -1, nil).town
	light, heavy := 0, 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		e.Asleep = true
		b.Entities[id] = e
		if b.wokenBy(id, Footsteps) {
			t.Fatal("footsteps woke", id)
		}
		woke := b.wokenBy(id, Knock)
		if woke != b.lightSleeper(id) {
			t.Fatal(id, "woke", woke, "but light sleeper", b.lightSleeper(id))
		}
		if woke {
			light++
		} else {
			heavy++
		}
	}
	if light == 0 || heavy == 0 {
		t.Fatal("everyone sleeps alike:", light, heavy)
	}
}
