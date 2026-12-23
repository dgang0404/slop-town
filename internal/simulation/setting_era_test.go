// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Making one town must not change the pack lists, or the next town made
// from them skips the setting. The new-game look makes a town, then the
// save makes it again from the same lists.
func TestASecondTownFromTheSamePackKeepsItsSetting(t *testing.T) {
	content, err := ComposeContent([]Pack{{
		Ref:       PackRef{"keepsake-pack", 1},
		Keepsakes: &ListEdit[Keepsake]{Entries: []Keepsake{{"tin-whistle", "tin whistle", "You spend a minute with the tin whistle."}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	first := townWith(t, 42, TownVillage, 0, -1, content).town
	second := townWith(t, 42, TownVillage, 0, -1, content).town
	if first.Setting == "" || first.Era == "" || second.Setting != first.Setting || second.Era != first.Era {
		t.Fatalf("setting lost on the second town: first %q %q, second %q %q", first.Setting, first.Era, second.Setting, second.Era)
	}
	if len(content.Businesses) != len(businessKinds) {
		t.Fatal("making a town changed the pack's business list", len(content.Businesses))
	}
}

// A pack that changes the business list keeps the town's setting, has its own
// places in the street, and stacks with another pack (docs/plans/
// workplaces-and-economy.md, the bug of 18 December 2026).
func TestAPackWithShopsKeepsTheSetting(t *testing.T) {
	t.Parallel()
	forge := BusinessKind{ID: "forge", Name: "forge", Job: "smith", Opens: 7, Closes: 15}
	kiosk := BusinessKind{ID: "kiosk", Name: "kiosk", Job: "kiosk keeper", Opens: 8, Closes: 16}
	library := BusinessKind{ID: "library", Name: "reading room", Job: "librarian", Opens: 9, Closes: 17, Station: "desk"}
	stack, err := ComposeContent([]Pack{
		{Ref: PackRef{"a-forge", 1}, Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{forge}}},
		{Ref: PackRef{"b-kiosk", 1}, Businesses: &ListEdit[BusinessKind]{Entries: []BusinessKind{kiosk}}},
		{Ref: PackRef{"c-library", 1}, Businesses: &ListEdit[BusinessKind]{Mode: ListChange, Entries: []BusinessKind{library}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	only, err := ComposeContent([]Pack{{Ref: PackRef{"forge-only", 1}, Businesses: &ListEdit[BusinessKind]{Mode: ListReplace, Entries: []BusinessKind{forge}}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, seed := range []int64{1, 2, 3, 5, 8, 42} {
		plain := townWith(t, seed, TownTown, 0, -1, nil).town
		b := townWith(t, seed, TownTown, 0, -1, stack).town
		if b.Setting == "" || b.Setting != plain.Setting || b.Era != plain.Era || b.Flavour != plain.Flavour {
			t.Fatal(seed, "the pack changed the setting:", b.Setting, b.Era, "was", plain.Setting, plain.Era)
		}
		for _, want := range []BusinessKind{forge, kiosk, library} {
			if b.InteriorKind != want.ID && !slices.Contains(b.businessList(), want) {
				t.Fatal(seed, "no", want.ID, "on the town's list")
			}
		}
		if !slices.ContainsFunc(b.Businesses, func(bz Business) bool { return bz.Kind == "forge" || bz.Kind == "kiosk" }) {
			t.Fatal(seed, "none of the packs' places opened")
		}
		if o := townWith(t, seed, TownVillage, 0, -1, only).town; o.Era == "" || !slices.Equal(o.businessList(), []BusinessKind{forge}) {
			t.Fatal(seed, "a replaced list:", o.Era, o.businessList())
		}
	}
}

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

// The new-game menu's Era and Climate (owner, 21 December 2026): a setting
// asked for is the town's; an era asked for picks a setting in it; a climate
// asked for is the town's; and each left empty is the seed's.
func TestEraAndClimateAsked(t *testing.T) {
	t.Parallel()
	kinds := []BusinessKind{{"smithy", "smithy", "blacksmith", 7, 17, ""}}
	old := catalog.Setting{ID: "old-town", Era: eraHistorical, Name: "an old market town", OldestLeast: 60, OldestMost: 150, Places: []catalog.SettingPlace{{Kind: "smithy"}}}
	older := catalog.Setting{ID: "older-town", Era: eraHistorical, Name: "an older town", OldestLeast: 60, OldestMost: 150, Places: []catalog.SettingPlace{{Kind: "smithy"}}}
	far := catalog.Setting{ID: "colony", Era: eraFuture, Name: "a colony town", OldestLeast: 5, OldestMost: 20, Places: []catalog.SettingPlace{{Kind: "smithy"}}}
	settings := func() ([]catalog.Setting, error) { return []catalog.Setting{old, older, far}, nil }
	climates := map[string]bool{}
	for seed := int64(1); seed <= 30; seed++ {
		town := &Town{Seed: seed}
		if _, err := town.inSetting(TownSetup{Settings: settings, Setting: "colony", Climate: climateWet}, kinds); err != nil || town.Setting != "colony" || town.Climate != climateWet {
			t.Fatal(seed, err, town.Setting, town.Climate)
		}
		town = &Town{Seed: seed}
		if _, err := town.inSetting(TownSetup{Settings: settings, Era: eraHistorical}, kinds); err != nil || town.Era != eraHistorical {
			t.Fatal(seed, err, town.Era)
		}
		climates[town.Climate] = true
	}
	if len(climates) < 4 {
		t.Fatal("the seed's climates are too few:", climates)
	}
	for _, bad := range []TownSetup{{Settings: settings, Setting: "atlantis"}, {Settings: settings, Era: eraPresent}, {Settings: settings, Climate: "balmy"}} {
		if _, err := (&Town{Seed: 1}).inSetting(bad, kinds); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}
