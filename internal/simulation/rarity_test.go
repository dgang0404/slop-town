// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// In a big list some things are rarer than others (owner, 22 December
// 2026): common plants come up far more often than rare ones, and rare ones
// still come up now and then.
func TestRareThingsComeUpRarely(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	rarity := map[string]string{}
	for _, w := range b.Words["{noun:scenery-flowers}"] {
		if b.fitsWord(w, wordMoment{stable: true, place: "street"}) {
			rarity[w.Word] = w.Tags["rarity"]
		}
	}
	per := map[string]int{}
	for _, r := range rarity {
		per[r]++
	}
	got := map[string]int{}
	for n := range 6000 {
		got[rarity[b.lineAt("scenery-flowers-name", "x", nil, wordMoment{stable: true, key: fmt.Sprint(n), place: "street"})]]++
	}
	each := func(r string) float64 { return float64(got[r]) / float64(per[r]) }
	if per[rarityRare] == 0 || got[rarityRare] == 0 {
		t.Fatalf("no rare flowers come up: %v of %v", got, per)
	}
	if each(rarityCommon) < 3*each(rarityRare) || each(rarityUncommon) < 1.5*each(rarityRare) {
		t.Errorf("each common flower came up %.0f times, uncommon %.0f, rare %.0f", each(rarityCommon), each(rarityUncommon), each(rarityRare))
	}
}
