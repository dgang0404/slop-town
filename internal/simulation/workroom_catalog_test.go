// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestWorkroomUsesCatalogStartingRoom(t *testing.T) {
	t.Parallel()
	c, err := (TownSetup{Workroom: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	if b.InteriorID != "town/workplace-1" || b.SupplyHolder != "town/object-1" {
		t.Fatal(b.InteriorID, b.SupplyHolder)
	}
	if _, ok := b.Entities["town/crate"]; ok {
		t.Fatal("legacy crate remained on a workroom town")
	}
}
