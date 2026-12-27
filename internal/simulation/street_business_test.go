// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Street jobs in a new sized town come from catalog places, not the leftover
// Go list, and a pack can still name a place of its own.
func TestStreetJobsComeFromCatalogPlaces(t *testing.T) {
	t.Parallel()
	rows, err := lexicon.StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 62 || rows[59].ID != "goods-yard" || rows[58].ID != "greenhouse" || rows[53].ID != "farm" || rows[56].ID != "press" || rows[57].ID != "allotments" || rows[48].ID != "arcade" || rows[49].ID != "wood" || rows[52].ID != "clay-pit" || rows[46].ID != "fire-station" || rows[47].ID != "builders-yard" || rows[45].ID != "herb-shop" { // Any town picks from its setting's (step 4), the herb shop follows the five food places.
		t.Fatal(len(rows), len(businessKinds))
	}
	for i, k := range businessKinds {
		if rows[i].ID != k.ID || rows[i].Name != k.Name || rows[i].Job != k.Job || rows[i].Opens != k.Opens || rows[i].Closes != k.Closes {
			t.Fatal(i, rows[i], k)
		}
	}
	settings, err := lexicon.Settings()
	if err != nil {
		t.Fatal(err)
	}
	// A place from the catalog, under its own words or the setting's (setting_era.go).
	regionPlaces, err := lexicon.RegionPlaces()
	if err != nil {
		t.Fatal(err)
	}
	fromCatalog := func(k BusinessKind) bool {
		for _, p := range regionPlaces[regionMidwest] { // A Midwest town's names (region.go).
			if p.Kind == k.ID && (p.Name == "" || p.Name == k.Name) && (p.Job == "" || p.Job == k.Job) {
				return true
			}
		}
		return slices.ContainsFunc(rows, func(row catalog.StreetBusiness) bool {
			return row.ID == k.ID && row.Name == k.Name && row.Job == k.Job
		}) || slices.ContainsFunc(settings, func(s catalog.Setting) bool {
			return slices.ContainsFunc(s.Places, func(p catalog.SettingPlace) bool {
				return p.Kind == k.ID && p.Name == k.Name && p.Job == k.Job
			})
		})
	}
	if c := townWith(t, 42, TownTown, 0, -1, nil); !restores(t, c.town, c) {
		t.Fatal("catalog street jobs don't restore")
	}
	seen := map[string]bool{}
	for seed := range int64(24) {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		// A smaller town draws from all its setting's places but the workplace's kind (step 4).
		if places := settingPlaces(t, b.Setting); len(b.CatalogBusinesses) != len(places)-1 || !b.sized() {
			t.Fatal(seed, len(b.CatalogBusinesses), len(places), b.ContentVersion)
		}
		for i := range b.Businesses {
			k := b.kindOf(&b.Businesses[i])
			if b.isStation(&b.Businesses[i]) || b.isWorkplace(&b.Businesses[i]) || b.isHall(&b.Businesses[i]) {
				continue // The law's (law.go), the town's own workplace, and the council's hall (council.go).
			}
			if z := b.publicPlace(k.ID); z != nil {
				if k.Name != b.serviceName(k.ID) || len(b.PlaceWork[k.ID]) == 0 {
					t.Fatal(seed, k)
				}
				continue
			}
			if !fromCatalog(k) {
				t.Fatal(seed, k)
			}
			if b.Career(b.Businesses[i].Worker) != k.Job+" at the "+k.Name {
				t.Fatal(seed, b.Career(b.Businesses[i].Worker), k)
			}
			seen[k.ID] = true
		}
	}
	if len(seen) < 3 {
		t.Fatal("the seed doesn't vary street jobs", seen)
	}
	lists, err := ComposeContent([]Pack{{Ref: PackRef{"shops", 1}, Businesses: &ListEdit[BusinessKind]{Mode: ListReplace, Entries: []BusinessKind{{"forge", "forge", "smith", 7, 15, ""}}}}})
	if err != nil {
		t.Fatal(err)
	}
	c := townWith(t, 42, TownCustom, 9, 1, lists)
	b := c.town
	if b.kindOf(&b.Businesses[0]).Job != "smith" || len(b.CatalogBusinesses) != 0 {
		t.Fatal(b.Businesses, b.CatalogBusinesses)
	}
	if !restores(t, b, c) {
		t.Fatal("a pack's street job doesn't restore")
	}
}

// The food places are street kinds like the rest, so a large town can have
// a workplace or a restaurant on its street, never the workplace's own kind,
// which is that kind's place in town (full-town-cleanup.md, step 3, part 4,
// piece 6).
func TestFoodPlacesJoinTheStreet(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	food := lexicon.Choices("baking-workplace")
	onStreet := 0
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) || !slices.Contains(food, bz.Kind) {
			continue
		}
		if bz.Kind == b.InteriorKind {
			t.Fatal("a second", bz.Kind, "beside the workplace")
		}
		if _, _, ok := b.workSpot(bz, bz.Worker); !ok || len(b.waresOf(bz)) == 0 {
			t.Fatal(bz.Kind, "without work or wares")
		}
		onStreet++
	}
	if onStreet == 0 { // The seed picks how many kinds a large town opens.
		t.Fatal("no food places on a large town's street")
	}
}

// A smaller town picks its places by seed from all its setting's, not the
// catalog's first ten (full-town-cleanup.md, step 4).
func TestASmallTownPicksItsPlacesBySeed(t *testing.T) {
	t.Parallel()
	rows, err := lexicon.StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	beyond := map[string]bool{}
	for seed := range int64(24) {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		for i := range b.Businesses {
			if j := slices.IndexFunc(rows, func(r catalog.StreetBusiness) bool { return r.ID == b.Businesses[i].Kind }); j >= 10 {
				beyond[b.Businesses[i].Kind] = true
			}
		}
	}
	if len(beyond) < 5 {
		t.Fatal("villages keep to the catalog's first ten:", beyond)
	}
}
