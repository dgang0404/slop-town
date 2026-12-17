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
	if len(rows) != 40 { // The first ten for any town, all forty for a big one (staff.go).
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
	fromCatalog := func(k BusinessKind) bool {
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
		if len(b.CatalogBusinesses) != smallTownBusinesses || !b.sized() {
			t.Fatal(seed, len(b.CatalogBusinesses), b.ContentVersion)
		}
		for i := range b.Businesses {
			k := b.kindOf(&b.Businesses[i])
			if b.isStation(&b.Businesses[i]) || b.isWorkplace(&b.Businesses[i]) {
				continue // The law's (law.go), and the town's own workplace.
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
