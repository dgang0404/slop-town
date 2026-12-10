// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
)

const furnishingCatalogVersion = 119

func (b *Town) startingUtensilID() string { return url.PathEscape(b.WorldID) + "/object-2" }

func (b *Town) supplyHolderID() string {
	if b.SupplyHolder != "" {
		return b.SupplyHolder
	}
	return url.PathEscape(b.WorldID) + "/crate"
}
func (setup TownSetup) generateStartingRoom(world string, clock *Timeline) (*Town, error) {
	if setup.beforeFamilies || setup.beforeLocationIDs || setup.LegacyRoom {
		return GenerateTown(world, clock)
	}
	if setup.Workplace == nil || setup.Furnishings == nil {
		return nil, fmt.Errorf("missing generation context for room furnishings")
	}
	if clock == nil {
		return nil, fmt.Errorf("missing generation context for room furnishings")
	}
	holder, tool, hd, td, err := setup.Furnishings(func(role string) uint64 { return seededSample(clock.seed, "furnishings/"+role, 0) })
	if err != nil {
		return nil, err
	}
	work, err := setup.Workplace(func(role string) uint64 { return seededSample(clock.seed, "workplace/"+role, 0) })
	if err != nil {
		return nil, err
	}
	b, row, err := generateStreet(world, clock)
	if err != nil {
		return nil, err
	}
	prefix := url.PathEscape(world) + "/"
	if len(work.Staff) == 0 {
		return nil, fmt.Errorf("workplace %q has no staff", work.Kind)
	}
	b.InteriorKind = work.Kind
	b.handRoles = slices.Clone(work.Hands) // staff.go
	if work.Goods != "bread" {
		b.WorkplaceGoods = work.Goods // Bread is saved as nothing, as before (workplace_goods.go).
	}
	if setup.Town != "" || ((setup.Practice || setup.Generated) && !setup.PreviousPracticeStaff) {
		b.BusinessDuty = &work.BusinessEntrance
		if err := validateShopDuty(b.BusinessDuty); err != nil {
			return nil, err
		}
		b.WorkJobs = maps.Clone(work.Jobs)
		if err := validateJobDefinitions(work.Staff, b.WorkJobs); err != nil {
			return nil, err
		}
		b.Staff = slices.Clone(work.Staff)
		for i := range b.Staff {
			b.Staff[i].PersonID = "person-" + strconv.Itoa(i+1)
		}
	}
	b.addInteriorWalls(row, prefix+"workplace-1", work.Entrance)
	b.SupplyHolder = prefix + "object-1"
	supply := SpatialEntity{Name: holder, Kind: Container, Placement: Placement{Cell: CellPosition{b.FloorID, 3, row - 1}}}
	utensil := SpatialEntity{Name: tool, Kind: Item, Portable: true, Placement: Placement{HolderID: b.SupplyHolder}}
	if setup.Town != "" || setup.Practice || setup.Generated {
		supply.CloseDetail, utensil.CloseDetail = hd, td
		utensil.DropSound = Clatter
	}
	b.Entities[b.SupplyHolder] = supply
	b.Entities[b.startingUtensilID()] = utensil
	return b, nil
}
