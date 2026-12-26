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
