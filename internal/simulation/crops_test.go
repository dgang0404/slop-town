// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// TestTheTownsCrops (farms and the mill, docs/plans/growing.md): each
// sized town grows a seeded share of the real crops, only those that suit
// its climate, with a grain for the mill and a named variety where there
// are some. Towns of one climate grow different crops.
func TestTheTownsCrops(t *testing.T) {
	t.Parallel()
	for _, climate := range Climates() {
		sets := map[string]bool{}
		for seed := int64(1); seed <= 3; seed++ {
			c, err := fullTown(TownSetup{Climate: climate}).NewCoordinator(Scope{"town", "main"}, seed)
			if err != nil {
				t.Fatal(err)
			}
			b := c.town
			if len(b.Crops) < townCrops.least {
				t.Fatal(climate, "town grows only", len(b.Crops))
			}
			var ids []string
			grain, variety := false, false
			for _, crop := range b.Crops {
				if !cropSuits(crop.Crop, climate) {
					t.Fatal(crop.ID, "doesn't grow in a", climate, "town")
				}
				grain = grain || crop.Kind == "grain"
				variety = variety || crop.Variety != ""
				ids = append(ids, crop.ID)
			}
			if !grain {
				t.Fatal("no grain for the mill in a", climate, "town")
			}
			if climate == climateTemperate && !variety {
				t.Fatal("no named variety in a temperate town")
			}
			if err := b.Validate(); err != nil {
				t.Fatal(err)
			}
			b.Crops[0].Variety = "Nonesuch"
			if b.validCrops() == nil {
				t.Fatal("a made-up variety passed")
			}
			slices.Sort(ids)
			sets[strings.Join(ids, ",")] = true
		}
		if len(sets) < 2 {
			t.Fatal("every", climate, "town grows the same")
		}
	}
}

// TestFarmsOnTheTrail (farms and the mill, docs/plans/growing.md): a big
// town opens the growing places its crops call for, along the trail, each
// kept by someone, never the player's workplace, and still leaves half of
// those with no work free.
func TestFarmsOnTheTrail(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := int64(1); seed <= 6; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		want := b.farmKindsFor()
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			if !slices.Contains([]string{farmKind, orchardKind, millKind, pressKind}, bz.Kind) {
				continue
			}
			seen[bz.Kind] = true
			if !slices.Contains(want, bz.Kind) || !b.trailSite(bz) || bz.Worker == "" || !b.onTrail(bz.Outside) {
				t.Fatal("seed", seed, "a", bz.Kind, "not on the trail, kept, or called for by", want)
			}
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []string{farmKind, millKind} {
		if !seen[kind] {
			t.Fatal("no big town of six has a", kind)
		}
	}
}
