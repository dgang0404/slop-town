// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestTownAgesUseCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["setting-town-workplace-age"] == "" {
		t.Fatal("opening detail phrases")
	}
	ages := b.townAges()
	if !strings.HasPrefix(ages, "The "+b.Workplace()+" has stood here for ") || strings.Contains(ages, "{") {
		t.Fatal(ages)
	}
}

func TestLastingTiePhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.Phrases["setting-lasting-quarrel"] == "" || b.Phrases["setting-lasting-married"] == "" {
		t.Fatal("missing lasting tie phrases")
	}
	for seed := range int64(30) {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		if tie := b.lastingTie(); tie != "" && strings.Contains(tie, "{") {
			t.Fatal(seed, tie)
		}
	}
}

func TestMysteryNarrationFromCatalog(t *testing.T) {
	t.Parallel()
	lists, err := ComposeContent([]Pack{mysteryPack()})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 42, TownVillage, 0, 0, lists).town
	if b.Phrases["mystery-narration-found"] == "" {
		t.Fatal("missing mystery narration phrase")
	}
	got := b.narration("found", map[string]string{"{victim}": "Alder", "{place}": "the street"})
	want := "Word spreads along the street like a chill: Alder has been found in the street, lying still."
	if got != want {
		t.Fatal(got)
	}
}
