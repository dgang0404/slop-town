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
