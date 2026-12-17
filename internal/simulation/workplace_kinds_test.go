// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// The seed picks the player's workplace from all the town's places, not
// only the food places, and from the places of the town's own setting; the
// street then leaves it out (full-town-cleanup.md, step 3, part 4, piece 6).
func TestStartingWorkplaceKindVariesBySeed(t *testing.T) {
	t.Parallel()
	kinds, jobs := map[string]bool{}, map[string]bool{}
	for seed := range int64(24) {
		c, err := fullTown(TownSetup{Difficulty: Hard, Workplace: lexicon.Workplace}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(seed, err)
		}
		b := c.town
		if b.InteriorKind == "" || b.InteriorID != url.PathEscape(b.WorldID)+"/workplace-1" {
			t.Fatal(seed, b.InteriorKind, b.InteriorID)
		}
		kinds[b.InteriorKind] = true
		jobs[b.PlayerJob] = true
		if b.PlayerJob == "" || b.Career(b.playerID()) != b.PlayerJob+" at the "+b.Workplace() {
			t.Fatal(seed, "the player has no job at the", b.Workplace(), b.Career(b.playerID()))
		}
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
		for _, place := range b.Businesses {
			if place.Kind == b.InteriorKind {
				t.Fatal(seed, "the street has a second", b.InteriorKind)
			}
		}
		if b.Setting != "" && !slices.ContainsFunc(settingPlaces(t, b.Setting), func(kind string) bool { return kind == b.InteriorKind }) {
			t.Fatal(seed, b.InteriorKind, "isn't a place of", b.Setting)
		}
	}
	if len(jobs) < 8 {
		t.Fatal("expected many jobs for the player across seeds", jobs)
	}
	if len(kinds) < 8 {
		t.Fatal("expected many workplace kinds across seeds", kinds)
	}
	for _, kind := range []string{"bakery", "bakeshop", "confectionery", "cookhouse", "restaurant"} {
		delete(kinds, kind)
	}
	if len(kinds) == 0 {
		t.Fatal("only food places were picked")
	}
	if work, err := lexicon.Workplace("", func(string) uint64 { return 0 }); err != nil || work.Kind == "" {
		t.Fatal(work.Kind, err)
	}
}

func TestEveryStartStillHasReachableFood(t *testing.T) {
	t.Parallel()
	prefix := "town/"
	for seed := range int64(24) {
		for _, size := range []string{TownVillage, TownTown} {
			b := townWith(t, seed, size, 0, -1, nil).town
			stand := b.Entities[prefix+"food-stand"]
			food := b.Entities[prefix+"stand-food"]
			player := b.Entities[b.playerID()].Placement.Cell
			if stand.Kind != Container || food.Kind != Item || food.Placement.HolderID != prefix+"food-stand" {
				t.Fatal(seed, size, stand, food)
			}
			at := stand.Placement.Cell
			_, _, reached := b.routeStep(player, func(c CellPosition) bool { return c.FloorID == at.FloorID && manhattanDistance(c, at) <= 1 })
			if !b.isFloorCell(at) || b.Cells[at.Y][at.X].Wall || !reached && manhattanDistance(player, at) > 1 {
				t.Fatal(seed, size, "food can't be walked to from the start", player, at)
			}
		}
	}
}

// settingPlaces are the kinds of place a setting has.
func settingPlaces(t *testing.T, id string) []string {
	t.Helper()
	settings, err := lexicon.Settings()
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, s := range settings {
		if s.ID == id {
			for _, p := range s.Places {
				kinds = append(kinds, p.Kind)
			}
		}
	}
	return kinds
}
