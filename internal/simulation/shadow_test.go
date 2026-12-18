// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestSevenLeans(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	seen := map[shadowMix]bool{}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		if len(b.ShadowProfile(id)) != shadowCount || b.shadowMix(id) != b.shadowMix(id) {
			t.Fatal(id)
		}
		seen[b.shadowMix(id)] = true
	}
	if len(seen) < 2 {
		t.Fatal(seen)
	}
	rates := *b.Shadow
	rates.Pool = slices.Clone(rates.Pool[1:])
	if rates.validate() == nil {
		t.Fatal("accepted missing key")
	}
}

func TestShadowAwakens(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	id, other := b.playerID(), b.TownsfolkID(1)
	b.Shadow.Counts = []int{shadowCount}
	calm := b.ShadowAt(id, other)
	withTraits(b, id, func(a *SpatialEntity) { a.Irritated = 1; a.Mood = -1 })
	upset := b.ShadowAt(id, other)
	if upset != b.ShadowAt(id, other) || upset[fault].OutOf >= calm[fault].OutOf {
		t.Fatal(calm, upset)
	}
	for b.now++; b.now < 1000; b.now++ {
		if upset[fault].Shows != b.ShadowAt(id, other)[fault].Shows {
			return
		}
	}
	t.Fatal("a trigger always had the same result")
}
