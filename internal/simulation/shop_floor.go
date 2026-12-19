// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// A shop's floor is drawn by the seed, as the workplace's is (world
// generation, round two; full-town-cleanup.md, step 3, part 4, piece 3): a
// room the seed sizes, with a spot for its counter by the way in ('k'), its
// station ('p') and its supplies ('c'). What stands on each spot comes from
// the shop's kind in the catalog (room_contents.sql). Drawing it again from
// the seed and the floor's ID gives the same floor, which is how a loaded
// shop is checked.

var shopSpec = interiorSpec{MinWidth: 4, MaxWidth: 6, MinHeight: 3, MaxHeight: 4, Rooms: []roomSpec{
	{Tag: 'S', Fixtures: []byte{'k', 'p', 'c'}},
}}

// shopPlacements are the catalog's placements on a shop's floor, by spot.
var shopPlacements = map[string]byte{"shop-front": 'k', "station": 'p', "shop-supplies": 'c'} // The tool ("shop-tool") goes in the supplies.

// shopFloor draws a shop's floor: its squares, and each marked spot, the
// way in ('e') among them.
func (b *Town) shopFloor(floorID string) ([][]TownCell, map[byte]CellPosition, error) {
	return b.drawFloor(floorID, "shop/plan/"+floorID, shopSpec)
}

// drawFloor draws a floor for a spec: its squares, and each marked spot.
func (b *Town) drawFloor(floorID, stream string, spec interiorSpec) ([][]TownCell, map[byte]CellPosition, error) {
	plan, err := planInterior(b.Seed, stream, spec)
	if err != nil {
		return nil, nil, err
	}
	cells := newCellsWide(len(plan.Plan), len(plan.Plan[0]))
	marks := map[byte]CellPosition{}
	for y, row := range plan.Plan {
		for x := range row {
			cells[y][x] = TownCell{SpaceID: floorID, Wall: row[x] == '#'}
			if row[x] != '#' && row[x] != '.' {
				marks[row[x]] = CellPosition{FloorID: floorID, X: x, Y: y}
			}
		}
	}
	return cells, marks, nil
}

// shopSpot is the square a catalog placement names on a shop's floor.
func (b *Town) shopSpot(bz *Business, placement string) (CellPosition, bool) {
	mark, ok := shopPlacements[placement]
	if !ok {
		return CellPosition{}, false
	}
	if b.townKept(bz) { // The law's station and the graveyard keep their fixed room: a counter beside the way in.
		east := bz.Entry
		east.X++
		return east, placement == "shop-front" && b.isFloorCell(east)
	}
	_, marks, err := b.shopFloor(bz.FloorID)
	if err != nil {
		return CellPosition{}, false
	}
	at, ok := marks[mark]
	return at, ok
}

// shopStations are what a shop's station can be for (job_duty.go).
var shopStations = []string{"bench", "desk", "chair"}

// placeShopTool puts a shop's tool inside its supplies, as the workplace's
// is: carried, and clattering when dropped.
func (b *Town) placeShopTool(bz *Business, fixture catalog.RoomFixture) error {
	holder := bz.FloorID + "/supplies"
	if b.Entities[holder].Kind != Container {
		return fmt.Errorf("no supplies for the tool in %s", bz.FloorID)
	}
	id := bz.FloorID + "/" + fixture.ID
	if err := b.placeRoomFixture(id, fixture, CellPosition{}); err != nil {
		return err
	}
	tool := b.Entities[id]
	tool.Portable, tool.DropSound = true, Clatter
	tool.Placement = Placement{HolderID: holder}
	b.Entities[id] = tool
	return nil
}

// shopStationAt is the station of the given use in the shop whose floor a
// square is on, if it has one.
func (b *Town) shopStationAt(equipment string, at CellPosition) (string, bool) {
	bz := b.businessOn(at.FloorID)
	if bz == nil || b.isWorkplace(bz) || b.kindOf(bz).Station != equipment {
		return "", false
	}
	return bz.FloorID + "/station", true
}

// shopSuppliesAt is the supplies of the shop whose floor a square is on.
func (b *Town) shopSuppliesAt(at CellPosition) (string, bool) {
	bz := b.businessOn(at.FloorID)
	if bz == nil || b.isWorkplace(bz) || b.Entities[bz.FloorID+"/supplies"].Kind != Container {
		return "", false
	}
	return bz.FloorID + "/supplies", true
}
