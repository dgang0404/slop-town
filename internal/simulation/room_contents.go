// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

const roomContentVersion = 127

func (b *Town) ensurePrepCell() {
	if b.PrepCell != (CellPosition{}) {
		return
	}
	door := b.Entities[b.streetDoorID()].Placement.Cell
	b.PrepCell = door
	b.PrepCell.X++
}

func (b *Town) addBusinessRoomFixtures(setup TownSetup, clock *Timeline) error {
	if b.ContentVersion < roomContentVersion || setup.RoomFixtures == nil || clock == nil {
		return nil
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		stream := "room/shop/" + bz.Kind
		fixtures, err := setup.RoomFixtures("*shop", func(role string) uint64 {
			return seededSample(clock.seed, stream+"/"+role, 0)
		})
		if err != nil {
			return err
		}
		for _, fixture := range fixtures {
			cell, ok := bz.fixtureCell(fixture.Placement)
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
	if b.ContentVersion >= closerLookVersion {
		e.SubtleDetail = fixture.Subtle
	}
	if b.ContentVersion >= quietSoundVersion {
		e.QuietSound = fixture.Quiet
	}
	b.Entities[id] = e
	return nil
}

func (b *Town) validBenchPlacement(id string, e SpatialEntity) bool {
	if b.validHomeFurnishing(id, e) {
		return true
	}
	if e.Placement.Cell == b.PrepCell {
		return id == url.PathEscape(b.WorldID)+"/prep-bench"
	}
	if b.ContentVersion >= roomContentVersion {
		if bz := b.businessAt(e.Placement.Cell); bz != nil {
			return id == bz.FloorID+"/counter"
		}
	}
	return false
}

func (bz *Business) fixtureCell(placement string) (CellPosition, bool) {
	switch placement {
	case "shop-front":
		east := bz.Entry
		east.X++
		if east.Y >= 0 && east.Y < len(bz.Cells) && east.X >= 0 && east.X < len(bz.Cells[east.Y]) && !bz.Cells[east.Y][east.X].Wall {
			return east, true
		}
	}
	return CellPosition{}, false
}
