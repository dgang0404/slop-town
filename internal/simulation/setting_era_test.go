// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// The seed picks the town's setting from the catalog's list, and only the
// places that setting has open on its streets, under its names
// (setting_era.go).
func TestSettingEras(t *testing.T) {
	t.Parallel()
	settings, err := lexicon.Settings()
	if err != nil {
		t.Fatal(err)
	}
	eras, flavours := map[string]int{}, map[string]int{}
	for seed := int64(1); seed <= 30; seed++ {
		b := townWith(t, seed, TownLarge, 0, -1, nil).town
		i := slices.IndexFunc(settings, func(s catalog.Setting) bool { return s.ID == b.Setting })
		// Every place the setting has, but the workplace's own kind (piece 6).
		if i < 0 || len(b.CatalogBusinesses) != len(settings[i].Places)-1 || slices.ContainsFunc(b.CatalogBusinesses, func(k BusinessKind) bool { return k.ID == b.InteriorKind }) {
			t.Fatal(seed, b.Setting, len(b.CatalogBusinesses))
		}
		if world := b.settingLine(settingWorld); world == "" || (settings[i].Era != eraPresent) == strings.HasPrefix(world, "Present day") {
			t.Fatal(seed, b.Setting, world)
		}
		if y := b.oldestYears(); y < settings[i].OldestLeast || y > settings[i].OldestMost {
			t.Fatal(seed, b.Setting, "oldest place", y, "years")
		}
		f := slices.IndexFunc(settings[i].Flavours, func(f catalog.Flavour) bool { return f.ID == b.Flavour })
		if f < 0 {
			t.Fatal(seed, b.Setting, "flavour", b.Flavour)
		}
		for _, kind := range b.FlavourPlaces { // A harbour has its fishmonger's.
			if !slices.ContainsFunc(b.Businesses, func(bz Business) bool { return bz.Kind == kind }) {
				t.Fatal(seed, b.Flavour, "has no", kind)
			}
		}
		if origin := b.settingLine(settingOrigin); !slices.ContainsFunc(settingLines, func(l SettingLine) bool {
			return slices.Contains(l.Flavours, b.Flavour) && b.settingText(l) == origin
		}) && slices.ContainsFunc(settingLines, func(l SettingLine) bool {
			return l.Kind == settingOrigin && l.suits(b.Setting, b.Flavour) && len(l.Flavours) > 0
		}) {
			t.Fatal(seed, b.Flavour, "told another origin:", origin)
		}
		flavours[b.Flavour]++
		eras[settings[i].Era]++
	}
	if len(eras) != 3 {
		t.Fatal("the seed doesn't reach every era:", eras)
	}
	if len(flavours) < 8 {
		t.Fatal("few flavours:", flavours)
	}
	t.Log(eras, flavours)
	kinds := []BusinessKind{{"pharmacy", "pharmacy", "pharmacist", 9, 18, ""}, {"smithy", "smithy", "blacksmith", 7, 17, ""}, {"photographer", "photographer's", "photographer", 9, 17, ""}}
	old := catalog.Setting{ID: "old-town", Era: eraHistorical, Name: "an old market town", OldestLeast: 60, OldestMost: 150, Places: []catalog.SettingPlace{{Kind: "smithy"}, {Kind: "pharmacy", Name: "apothecary's", Job: "apothecary"}}}
	far := catalog.Setting{ID: "colony", Era: eraFuture, Name: "a colony town", OldestLeast: 5, OldestMost: 20, Places: []catalog.SettingPlace{{Kind: "smithy", Name: "fabricator's", Job: "fabricator"}}}
	picked := map[string]int{}
	for seed := int64(1); seed <= 40; seed++ {
		town := &Town{Seed: seed}
		setup := TownSetup{Settings: func() ([]catalog.Setting, error) { return []catalog.Setting{old, far}, nil }}
		got, err := town.inSetting(setup, kinds)
		if err != nil {
			t.Fatal(err)
		}
		picked[town.Setting]++
		switch town.Setting {
		case "old-town":
			want := []BusinessKind{{"smithy", "smithy", "blacksmith", 7, 17, ""}, {"pharmacy", "apothecary's", "apothecary", 9, 18, ""}}
			if !slices.Equal(got, want) {
				t.Fatal(got)
			}
		case "colony":
			if len(got) != 1 || got[0].Name != "fabricator's" || got[0].Job != "fabricator" {
				t.Fatal(got)
			}
		default:
			t.Fatal("picked", town.Setting)
		}
	}
	if picked["old-town"] == 0 || picked["colony"] == 0 {
		t.Fatal("the seed always picks the same:", picked)
	}
	bad := catalog.Setting{ID: "x", Era: "someday", Name: "x", OldestLeast: 5, OldestMost: 9, Places: []catalog.SettingPlace{{Kind: "smithy"}}}
	unknown := catalog.Setting{ID: "y", Era: eraFuture, Name: "y", OldestLeast: 5, OldestMost: 9, Places: []catalog.SettingPlace{{Kind: "spaceport"}}}
	for _, s := range []catalog.Setting{bad, unknown} {
		setup := TownSetup{Settings: func() ([]catalog.Setting, error) { return []catalog.Setting{s}, nil }}
		if _, err := (&Town{Seed: 1}).inSetting(setup, kinds); err == nil {
			t.Fatal("accepted", s.ID)
		}
	}
	t.Log(picked)
}
