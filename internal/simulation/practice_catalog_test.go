// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestPracticeCatalogUsesStartingRoom(t *testing.T) {
	b, err := (TownSetup{Practice: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food}).Generate("town", NewTimeline(42))
	if err != nil {
		t.Fatal(err)
	}
	if b.InteriorID != "town/workplace-1" || b.InteriorKind == "" || b.SupplyHolder != "town/object-1" {
		t.Fatal(b.InteriorID, b.InteriorKind, b.SupplyHolder)
	}
	if _, legacy := b.Entities["town/crate"]; legacy {
		t.Fatal("legacy crate remained")
	}
	if b.Home == nil {
		t.Fatal("practice needs a home for place memory")
	}
}
