// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestTownAgesUseCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < openingDetailWordingVersion || b.Phrases["setting-town-workplace-age"] == "" {
		t.Fatal("opening detail phrases")
	}
	ages := b.townAges()
	if !strings.HasPrefix(ages, "The bakery has stood here for ") || strings.Contains(ages, "{") {
		t.Fatal(ages)
	}
}

func TestMysteryNarrationFromCatalog(t *testing.T) {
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