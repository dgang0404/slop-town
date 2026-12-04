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

func (b *Bakery) startingUtensilID() string { return url.PathEscape(b.WorldID) + "/object-2" }

func (b *Bakery) supplyHolderID() string {
	if b.SupplyHolder != "" {
		return b.SupplyHolder
	}
	return url.PathEscape(b.WorldID) + "/crate"
}
func (setup BakerySetup) generateStartingRoom(world string, clock *Timeline) (*Bakery, error) {
	if setup.Town == "" || setup.beforeFamilies || setup.beforeLocationIDs {
		return GenerateBakery(world, clock)
	}
	if setup.Workplace == nil || setup.Furnishings == nil || clock == nil {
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
	b.BusinessDuty = &work.BusinessEntrance
	if err := validateShopDuty(b.BusinessDuty); err != nil {
		return nil, err
	}
	b.WorkJobs = maps.Clone(work.Jobs)
	if err := validateJobDefinitions(work.Staff, b.WorkJobs); err != nil {
		return nil, err
	}
	b.InteriorKind = work.Kind
	b.Staff = slices.Clone(work.Staff)
	for i := range b.Staff {
		b.Staff[i].PersonID = "person-" + strconv.Itoa(i+1)
	}
	b.addInteriorWalls(row, prefix+"workplace-1", work.Entrance)
	b.SupplyHolder = prefix + "object-1"
	b.Entities[b.SupplyHolder] = SpatialEntity{Name: holder, Kind: Container, Placement: Placement{Cell: CellPosition{b.FloorID, 3, row - 1}}, CloseDetail: hd}
	b.Entities[b.startingUtensilID()] = SpatialEntity{Name: tool, Kind: Item, Portable: true, DropSound: Clatter, Placement: Placement{HolderID: b.SupplyHolder}, CloseDetail: td}
	return b, nil
}
