// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestLegacyWorkplaceCommandReachesCatalogInterior(t *testing.T) {
	b := townWith(t, 1, TownVillage, 0, -1, nil).bakery
	if b.InteriorKind == "bakery" {
		t.Fatal("test needs a non-bakery workplace")
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	for _, target := range []string{prefix + "bakery", prefix + "shop", prefix + b.InteriorKind} {
		if got := b.resolveWorkplace(target); got != b.InteriorID {
			t.Fatal(target, got, b.InteriorID)
		}
	}
	if name := b.placeName(b.resolveWorkplace(prefix + "bakery")); name != "the "+b.InteriorKind {
		t.Fatal(name)
	}
	c, err := (BakerySetup{SecondTable: true, MinuteClock: true, Town: TownVillage, Difficulty: Easy,
		Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food}).NewCoordinator(Scope{"bakery", "main"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	player := c.bakery.playerID()
	for _, r := range trip(t, c, "in", prefix+"bakery") {
		if r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if !c.bakery.inPlace(c.bakery.Entities[player].Placement.Cell, c.bakery.InteriorID) {
		t.Fatal("legacy command did not enter the starting workplace")
	}
	if b42 := townWith(t, 42, TownVillage, 0, -1, nil).bakery; b42.InteriorKind != "bakery" ||
		b42.resolveWorkplace(prefix+"bakery") != b42.InteriorID {
		t.Fatal("seed 42 bakery alias", b42.InteriorKind, b42.InteriorID)
	}
}