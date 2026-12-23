// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// In a big list some things are rarer than others (owner, 22 December
// 2026): common plants come up far more often than rare ones, and rare ones
// still come up now and then.
func TestRareThingsComeUpRarely(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	b.Climate = climateTemperate // The longest list; the climate's own isn't the point here.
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

// Names are the other way round (owner, 22 December 2026): the everyday ones
// are the rare finds, and David the rarest of all. A list with no rarities,
// as a pack's, is drawn from evenly.
func TestEverydayNamesAreTheRareOnes(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	given := b.givenNameList()
	rarity := map[string]string{}
	for _, n := range given {
		rarity[n.Name] = n.Rarity
	}
	if rarity["David"] != rarityVeryRare || rarity["Michael"] != rarityRare || rarity["Thaddeus"] != "" {
		t.Fatalf("David %q, Michael %q, Thaddeus %q", rarity["David"], rarity["Michael"], rarity["Thaddeus"])
	}
	per, got := map[string]int{}, map[string]int{}
	for _, r := range rarity {
		per[r]++
	}
	for n := range uint64(200000) {
		got[pickName(given, seededSample(7, "names", n)).Rarity]++
	}
	each := func(r string) float64 { return float64(got[r]) / float64(per[r]) }
	if !(each("") > each(rarityUncommon) && each(rarityUncommon) > each(rarityRare) && each(rarityRare) > each(rarityVeryRare) && got[rarityVeryRare] > 0) {
		t.Errorf("each common name came up %.0f times, uncommon %.0f, rare %.0f, David %d", each(""), each(rarityUncommon), each(rarityRare), got[rarityVeryRare])
	}
	plain := []NameEntry{{ID: "ada", Name: "Ada"}, {ID: "bo", Name: "Bo"}}
	if pickName(plain, 0).Name != "Ada" || pickName(plain, 1).Name != "Bo" {
		t.Error("a list with no rarities isn't drawn evenly")
	}
}

// The town's animals are rare finds too: across many towns, a rare animal
// lives in far fewer than a common one, and every animal has its round.
func TestRareAnimalsLiveInFewTowns(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	rarity := map[string]string{}
	for _, pair := range strings.Fields(b.phraseBody("wild-rarity", "")) {
		kind, r, _ := strings.Cut(pair, ":")
		rarity[kind] = r
	}
	for _, kind := range wildKinds {
		if b.phraseBody("wild-"+kind, "") == "" || rarity[kind] == "" {
			t.Errorf("%s has no round or no rarity", kind)
		}
	}
	towns := map[string]int{}
	per := map[string]int{}
	for _, r := range rarity {
		per[r]++
	}
	for seed := range int64(400) {
		b.Seed = seed
		for _, a := range b.wildResidents() {
			towns[rarity[a.kind]]++
		}
	}
	each := func(r string) float64 { return float64(towns[r]) / float64(per[r]) }
	if towns[rarityRare] == 0 || each(rarityCommon) < 2*each(rarityRare) {
		t.Errorf("a common animal lives in %.0f towns of 400, uncommon %.0f, rare %.0f", each(rarityCommon), each(rarityUncommon), each(rarityRare))
	}
}
