// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestLegacyWorkplaceCommandReachesCatalogInterior(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownVillage, 0, -1, nil).town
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
	c, err := (TownSetup{SecondTable: true, MinuteClock: true, Town: TownVillage, Difficulty: Easy,
		Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food}).NewCoordinator(Scope{"town", "main"}, 1)
	if err != nil {
		t.Fatal(err)
	}
	player := c.town.playerID()
	for _, r := range trip(t, c, "in", prefix+"bakery") {
		if r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	if !c.town.inPlace(c.town.Entities[player].Placement.Cell, c.town.InteriorID) {
		t.Fatal("legacy command did not enter the starting workplace")
	}
	if b42 := townWith(t, 42, TownVillage, 0, -1, nil).town; b42.InteriorKind != "bakery" ||
		b42.resolveWorkplace(prefix+"bakery") != b42.InteriorID {
		t.Fatal("seed 42 bakery alias", b42.InteriorKind, b42.InteriorID)
	}
}
