// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestCatalogPrepBenchSeed42(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	bench := c.town.Entities["town/workplace-1/bench"]
	if bench.Kind != Bench || bench.Name != "prep bench" {
		t.Fatal("unexpected prep bench", bench)
	}
}

func TestCatalogShopFixture(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 8, 2, nil)
	if len(c.town.Businesses) < 1 {
		t.Fatal("expected businesses")
	}
	bz := &c.town.Businesses[0]
	fixtures, err := lexicon.RoomFixtures("*shop", func(role string) uint64 {
		return seededSample(c.town.Seed, "room/shop/"+bz.Kind+"/"+role, 0)
	})
	if err != nil {
		t.Fatal(err)
	}
	id := bz.FloorID + "/" + fixtures[0].ID
	entity := c.town.Entities[id]
	if entity.Kind != Bench || entity.Name != fixtures[0].Name || entity.Placement.Cell.FloorID != bz.FloorID {
		t.Fatal("missing shop fixture", entity, id)
	}
}
