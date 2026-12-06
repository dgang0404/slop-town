// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestStartingWorkplaceKindVariesBySeed(t *testing.T) {
	kinds := map[string]bool{}
	for seed := range int64(24) {
		b := townWith(t, seed, TownVillage, 0, -1, nil).bakery
		if b.InteriorKind == "" || b.InteriorID != url.PathEscape(b.WorldID)+"/workplace-1" {
			t.Fatal(seed, b.InteriorKind, b.InteriorID)
		}
		kinds[b.InteriorKind] = true
		if b.InteriorKind == "bakeshop" {
			if len(b.Staff) != 2 || b.Staff[0].Role != "cook" || b.Staff[1].Role != "steward" {
				t.Fatal(seed, b.Staff)
			}
			if !b.isBaker(b.firstWorker("cook")) {
				t.Fatal("cook should run the baking shift")
			}
		}
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
	}
	if len(kinds) < 2 {
		t.Fatal("expected multiple workplace kinds across seeds", kinds)
	}
	if b := townWith(t, 42, TownVillage, 0, -1, nil).bakery; b.InteriorKind != "bakery" {
		t.Fatal("seed 42 should keep the bakery for the base-game transcript", b.InteriorKind)
	}
	work, err := lexicon.Workplace(func(role string) uint64 { return 0 })
	if err != nil || work.Kind != "bakery" {
		t.Fatal(work.Kind, err)
	}
}

func TestEveryStartStillHasReachableFood(t *testing.T) {
	prefix := "bakery/"
	for seed := range int64(24) {
		for _, size := range []string{TownVillage, TownTown} {
			b := townWith(t, seed, size, 0, -1, nil).bakery
			stand := b.Entities[prefix+"food-stand"]
			food := b.Entities[prefix+"stand-food"]
			player := b.Entities[b.playerID()].Placement.Cell
			if stand.Kind != Container || food.Kind != Item || food.Placement.HolderID != prefix+"food-stand" {
				t.Fatal(seed, size, stand, food)
			}
			at := stand.Placement.Cell
			if !b.isFloorCell(at) || b.Cells[at.Y][at.X].Wall || at.Y <= player.Y {
				t.Fatal(seed, size, "food is not south on the street walk", player, at)
			}
		}
	}
}