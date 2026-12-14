// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestPracticeTownUsesCatalogByDefault(t *testing.T) {
	t.Parallel()
	b, err := townCatalog(TownSetup{Practice: true}).Generate("town", NewTimeline(42))
	if err != nil {
		t.Fatal(err)
	}
	if b.InteriorID != "town/workplace-1" {
		t.Fatal(b.InteriorID)
	}
}

func TestBareTownUsesCatalogStartingRoom(t *testing.T) {
	t.Parallel()
	b, err := (TownSetup{Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings}).Generate("town", NewTimeline(42))
	if err != nil {
		t.Fatal(err)
	}
	if b.InteriorID != "town/workplace-1" || b.SupplyHolder != "town/object-1" {
		t.Fatal(b.InteriorID, b.SupplyHolder)
	}
	if _, legacy := b.Entities["town/crate"]; legacy {
		t.Fatal("legacy crate remained")
	}
}
