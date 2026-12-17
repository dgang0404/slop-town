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
	if setup.Content != nil && len(setup.Content.Businesses) > 0 && !slices.Equal(setup.Content.Businesses, businessKinds) {
		return setup.Content.Businesses, nil
	}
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
		kinds = slices.DeleteFunc(kinds, func(k BusinessKind) bool { return k.ID == b.InteriorKind }) // The workplace is that kind's place in town (piece 6).
		if !setup.bigTown() && len(kinds) > smallTownBusinesses {
			kinds = kinds[:smallTownBusinesses] // A smaller town keeps to the catalog's first ten (staff.go).
		}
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
	if !setup.bigTown() && len(kinds) > smallTownBusinesses {
		kinds = kinds[:smallTownBusinesses]
	}
	if len(kinds) == 0 {
		return BusinessKind{}, fmt.Errorf("no places for the workplace")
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
