// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

func (b *Town) addBusinessRoomFixtures(setup TownSetup, clock *Timeline) error {
	if setup.RoomFixtures == nil || clock == nil {
		return nil
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.isWorkplace(bz) {
			continue // Its own things stand on its drawn floor (workplace_floor.go).
		}
		stream := "room/shop/" + bz.Kind
		fixtures, err := setup.RoomFixtures("*shop/"+bz.Kind, func(role string) uint64 {
			return seededSample(clock.seed, stream+"/"+role, 0)
		})
		if err != nil {
			return err
		}
		for _, fixture := range fixtures {
			if fixture.Placement == "shop-tool" {
				if err := b.placeShopTool(bz, fixture); err != nil {
					return err
				}
				continue
			}
			cell, ok := b.shopSpot(bz, fixture.Placement) // shop_floor.go
			if !ok {
				return fmt.Errorf("no placement %q in %s", fixture.Placement, bz.FloorID)
			}
			if err := b.placeRoomFixture(bz.FloorID+"/"+fixture.ID, fixture, cell); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *Town) placeRoomFixture(id string, fixture catalog.RoomFixture, cell CellPosition) error {
	kind := EntityKind(fixture.EntityKind)
	if kind == "" {
		return fmt.Errorf("unknown fixture entity kind %q", fixture.EntityKind)
	}
	e := SpatialEntity{Name: fixture.Name, Kind: kind, Placement: Placement{Cell: cell}, CloseDetail: fixture.CloseDetail}

	e.SubtleDetail = fixture.Subtle

	e.QuietSound = fixture.Quiet

	b.Entities[id] = e
	return nil
}

func (b *Town) validBenchPlacement(id string, e SpatialEntity) bool {
	if b.validComfort(id, e) || b.validHomeFurnishing(id, e) || b.validInstrument(id, e) || id == b.conveniencesID() && b.outdoors(e.Placement.Cell) {
		return true
	}
	if e.Placement.Cell == b.PrepCell {
		return id == b.workplaceFixtureID(benchSlot)
	}

	if bz := b.businessAt(e.Placement.Cell); bz != nil {
		return id == bz.FloorID+"/counter" || id == bz.FloorID+"/station"
	}

	return false
}
