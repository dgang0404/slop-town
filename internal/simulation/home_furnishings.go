// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Seeded room contents (docs/plans/depth.md, item 6). In a
// sized town the player's home is furnished from the offline
// catalog: ordinary furniture that fits the kind of home, with seeded words.
// Furniture is plain to see, as people, doors and the bed are. Its small
// details (a crooked frame, a ring left by a cup) are separate, and show only
// on a closer look. A van has no room to spare.
// homeFixtureCells are the free squares each kind of home puts furniture on,
// by the catalog's placement name.
var homeFixtureCells = map[string]map[string][2]int{
	houseHome:     {"living-seat": {1, 2}, "living-wall": {0, 2}, "bedside": {2, 2}},
	apartmentHome: {"seat": {1, 2}},
	basementHome:  {"seat": {1, 2}},
}

// Townsfolk homes (version 205). Each townsperson's flat gets its own seeded
// furniture from the catalog's resident rows: somewhere to sit and a picture
// on the wall, their names drawn for that household. Their details, smaller
// details and quiet sounds come from the same rows as the player's home.

// upstairsFixtures are the pieces that stand upstairs in a two-floor home,
// by the bed (upstairs.go).
var upstairsFixtures = map[string]bool{"bedside": true}

// fixtureFloor is the floor of a home a piece stands on.
func fixtureFloor(h *Home, placement string) string {
	if h.OtherFloorID != "" && upstairsFixtures[placement] {
		return h.OtherFloorID
	}
	return h.FloorID
}

// residentFixtureCells are the free squares in a townsperson's flat. A
// family's house is furnished as the player's would be.
var residentFixtureCells = map[string][2]int{"seat": {1, 2}, "wall": {2, 2}}

// residentFurnishing is the catalog location and squares for a townsperson's home.
func residentFurnishing(kind string) (string, map[string][2]int, bool) {
	switch kind {
	case apartmentHome, flatHome:
		return "*home-resident", residentFixtureCells, true
	case houseHome:
		return "*home-house", homeFixtureCells[houseHome], true
	}
	return "", nil, false
}

func (b *Town) addHomeFurnishings(setup TownSetup, clock *Timeline) error {
	h := b.Home
	if h == nil || setup.RoomFixtures == nil || clock == nil {
		return nil
	}
	cells, ok := homeFixtureCells[h.Kind]
	if !ok {
		return nil
	}
	return b.furnishHome(setup, clock, h, "*home-"+h.Kind, "room/home/"+h.Kind, cells)
}

// addTownsfolkFurnishings furnishes every townsperson's flat.
func (b *Town) addTownsfolkFurnishings(setup TownSetup, clock *Timeline) error {
	if setup.RoomFixtures == nil || clock == nil {
		return nil
	}
	for i := range b.Homes {
		h := &b.Homes[i]
		location, cells, ok := residentFurnishing(h.Kind)
		if !ok {
			continue
		}
		if err := b.furnishHome(setup, clock, h, location, "room/home/"+h.Owner, cells); err != nil {
			return err
		}
	}
	return nil
}

func (b *Town) furnishHome(setup TownSetup, clock *Timeline, h *Home, location, stream string, cells map[string][2]int) error {
	fixtures, err := setup.RoomFixtures(location, func(role string) uint64 {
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
		cell := CellPosition{FloorID: fixtureFloor(h, fixture.Placement), X: at[0], Y: at[1]}
		if h.floorCells(cell.FloorID)[cell.Y][cell.X].Wall {
			return fmt.Errorf("placement %q in a %s is a wall", fixture.Placement, h.Kind)
		}
		if err := b.placeRoomFixture(h.FloorID+"/"+fixture.ID, fixture, cell); err != nil {
			return err
		}
	}
	return nil
}

// validHomeFurnishing is whether a fixed piece belongs on a home's floor.
func (b *Town) validHomeFurnishing(id string, e SpatialEntity) bool {
	fits := func(h *Home, cells map[string][2]int) bool {
		if !h.onFloor(e.Placement.Cell.FloorID) || !strings.HasPrefix(id, h.FloorID+"/") {
			return false
		}
		for placement, at := range cells {
			if e.Placement.Cell == (CellPosition{FloorID: fixtureFloor(h, placement), X: at[0], Y: at[1]}) {
				return true
			}
		}
		return false
	}
	for i := range b.Homes {
		if _, cells, ok := residentFurnishing(b.Homes[i].Kind); ok && fits(&b.Homes[i], cells) {
			return true
		}
	}
	return b.Home != nil && fits(b.Home, homeFixtureCells[b.Home.Kind])
}
