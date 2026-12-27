// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

func catalogBusinessKinds(rows []catalog.StreetBusiness) []BusinessKind {
	kinds := make([]BusinessKind, len(rows))
	for i, row := range rows {
		kinds[i] = BusinessKind{ID: row.ID, Name: row.Name, Job: row.Job, Opens: row.Opens, Closes: row.Closes, Station: row.Station}
	}
	return kinds
}

func (setup TownSetup) streetBusinessKinds(b *Town) ([]BusinessKind, error) {
	if setup.StreetBusinesses != nil {
		rows, err := setup.StreetBusinesses()
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			return nil, fmt.Errorf("missing street businesses")
		}
		kinds := catalogBusinessKinds(rows)
		if kinds, err = b.inSetting(setup, kinds); err != nil { // setting_era.go
			return nil, err
		}
		kinds = b.withPackBusinesses(setup.Content, kinds)
		kinds = slices.DeleteFunc(kinds, func(k BusinessKind) bool { return k.ID == b.InteriorKind }) // The workplace is that kind's place in town (piece 6).
		for _, k := range kinds {
			if !validBusinessKind(k) {
				return nil, fmt.Errorf("invalid catalog business %q", k.ID)
			}
		}
		return kinds, nil
	}
	if setup.Content != nil && len(setup.Content.Businesses) > 0 {
		return setup.Content.Businesses, nil
	}
	return slices.Clone(businessKinds), nil
}

// withPackBusinesses lays a pack's changes to the business list over the
// places the town's setting has: a kind it adds or rewords is in town, one it
// takes away isn't, and a list it replaces is the whole street. The setting
// is picked either way, so a pack's town keeps its era.
func (b *Town) withPackBusinesses(content *TownContent, kinds []BusinessKind) []BusinessKind {
	if content == nil || len(content.Businesses) == 0 {
		return kinds
	}
	base := map[string]BusinessKind{}
	for _, k := range businessKinds {
		base[k.ID] = k
	}
	replaced := !slices.ContainsFunc(content.Businesses, func(k BusinessKind) bool { return base[k.ID] == k })
	if replaced {
		return slices.Clone(content.Businesses)
	}
	kinds = slices.DeleteFunc(slices.Clone(kinds), func(k BusinessKind) bool {
		_, listed := base[k.ID]
		return listed && !slices.ContainsFunc(content.Businesses, func(c BusinessKind) bool { return c.ID == k.ID })
	})
	for _, k := range content.Businesses {
		if base[k.ID] == k {
			continue // The base game's own, which the setting decides.
		}
		if _, changed := base[k.ID]; !changed {
			b.PackPlaces = append(b.PackPlaces, k.ID)
		}
		if i := slices.IndexFunc(kinds, func(o BusinessKind) bool { return o.ID == k.ID }); i >= 0 {
			kinds[i] = k
		} else {
			kinds = append(kinds, k)
		}
	}
	return kinds
}

// workplaceKind is the seed's pick of the player's workplace among the
// places the town's setting and size give it (full-town-cleanup.md, step 3,
// part 4, piece 6); the street then leaves it out. With no catalog street,
// the workplace's catalog chooses.
func (setup TownSetup) workplaceKind(b *Town) (BusinessKind, error) {
	if setup.StreetBusinesses == nil || (setup.Content != nil && len(setup.Content.Businesses) > 0) {
		return BusinessKind{}, nil
	}
	rows, err := setup.StreetBusinesses()
	if err != nil {
		return BusinessKind{}, err
	}
	kinds, err := b.inSetting(setup, catalogBusinessKinds(rows)) // setting_era.go
	if err != nil {
		return BusinessKind{}, err
	}
	if len(kinds) == 0 {
		return BusinessKind{}, fmt.Errorf("no places for the workplace")
	}
	kinds = slices.DeleteFunc(slices.Clone(kinds), func(k BusinessKind) bool { return slices.Contains(trailSiteKinds, k.ID) || k.ID == allotmentsKind }) // Never the workplace (trail_sites.go, allotments.go).
	// The arcade came after the rest (job_cabinet.go): it has a draw of its
	// own, last, so no other town's workplace changes.
	arcade := slices.IndexFunc(kinds, func(k BusinessKind) bool { return k.ID == arcadeKind })
	var arcadeRow BusinessKind
	if arcade >= 0 && len(kinds) > 1 {
		arcadeRow = kinds[arcade]
		kinds = slices.Delete(slices.Clone(kinds), arcade, arcade+1)
	}
	for _, kind := range []string{"builders-yard", "fire-station", "herb-shop"} {
		if i := slices.IndexFunc(kinds, func(k BusinessKind) bool { return k.ID == kind }); i >= 0 && len(kinds) > 1 {
			if b.rangeFor("workplace/"+kind, 0, len(kinds)-1) == 0 {
				return kinds[i], nil
			}
			kinds = slices.Delete(kinds, i, i+1)
		}
	}
	if arcadeRow.ID != "" && b.rangeFor("workplace/"+arcadeKind, 0, len(kinds)) == 0 {
		return arcadeRow, nil
	}
	return kinds[seededSample(b.Seed, "workplace/kind", 0)%uint64(len(kinds))], nil
}

func (b *Town) applyStreetBusinesses(setup TownSetup) error {
	kinds, err := setup.streetBusinessKinds(b)
	if err != nil {
		return err
	}
	if setup.Wares != nil {
		if b.CatalogWares, err = setup.Wares(); err != nil { // What they sell (shops.go).
			return err
		}
	}
	if setup.Content != nil {
		for _, w := range setup.Content.Wares { // What a pack's shops sell.
			b.CatalogWares = append(b.CatalogWares, catalog.Ware{Kind: w.Kind, Name: w.Name, Least: w.Least, Most: w.Most, Use: w.Use})
		}
	}
	if setup.PlaceRoles != nil && setup.Content == nil {
		if b.PlaceRoles, err = setup.PlaceRoles(); err != nil { // roles.go
			return err
		}
	}
	if setup.Bugs != nil {
		list, details, err := setup.Bugs()
		if err != nil {
			return err
		}
		b.chooseBugs(list, details) // bugs.go
	}
	if setup.Crops != nil {
		list, err := setup.Crops()
		if err != nil {
			return err
		}
		b.chooseCrops(list) // crops.go
	}
	b.addLocalSpecies()
	if err := b.takePlaceWork(setup, kinds); err != nil { // place_work.go
		return err
	}
	if setup.Content != nil {
		b.Content.Businesses = kinds
		return nil
	}
	b.CatalogBusinesses = kinds
	return nil
}
