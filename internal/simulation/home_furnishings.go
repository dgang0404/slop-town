// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Seeded room contents (docs/plans/depth.md, item 6). From
// homeFurnishingVersion the player's home is furnished from the offline
// catalog: ordinary furniture that fits the kind of home, with seeded words.
// Furniture is plain to see, as people, doors and the bed are. Its small
// details (a crooked frame, a ring left by a cup) are separate, and show only
// on a closer look. A van has no room to spare.
const homeFurnishingVersion = 198

// homeFixtureCells are the free squares each kind of home puts furniture on,
// by the catalog's placement name.
var homeFixtureCells = map[string]map[string][2]int{
	houseHome:     {"living-seat": {1, 2}, "living-wall": {0, 2}, "bedside": {4, 3}},
	apartmentHome: {"seat": {1, 2}},
	basementHome:  {"seat": {1, 2}},
}

func (b *Town) addHomeFurnishings(setup TownSetup, clock *Timeline) error {
	h := b.Home
	if h == nil || b.ContentVersion < homeFurnishingVersion || setup.RoomFixtures == nil || clock == nil {
		return nil
	}
	cells, ok := homeFixtureCells[h.Kind]
	if !ok {
		return nil
	}
	stream := "room/home/" + h.Kind
	fixtures, err := setup.RoomFixtures("*home-"+h.Kind, func(role string) uint64 {
		return seededSample(clock.seed, stream+"/"+role, 0)
	})
	if err != nil {
		return err
	}
	for _, fixture := range fixtures {
		at, ok := cells[fixture.Placement]
		if !ok {
			return fmt.Errorf("no placement %q in a %s", fixture.Placement, h.Kind)
		}
		cell := CellPosition{FloorID: h.FloorID, X: at[0], Y: at[1]}
		if h.Cells[cell.Y][cell.X].Wall {
			return fmt.Errorf("placement %q in a %s is a wall", fixture.Placement, h.Kind)
		}
		if err := b.placeRoomFixture(h.FloorID+"/"+fixture.ID, fixture, cell); err != nil {
			return err
		}
	}
	return nil
}

// validHomeFurnishing is whether a fixed piece belongs on the player's home floor.
func (b *Town) validHomeFurnishing(id string, e SpatialEntity) bool {
	h := b.Home
	if b.ContentVersion < homeFurnishingVersion || h == nil || e.Placement.Cell.FloorID != h.FloorID || !strings.HasPrefix(id, h.FloorID+"/") {
		return false
	}
	for _, at := range homeFixtureCells[h.Kind] {
		if e.Placement.Cell.X == at[0] && e.Placement.Cell.Y == at[1] {
			return true
		}
	}
	return false
}
