// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// A toilet and a table that can be seen (owner, 20 December 2026: "there does
// not seem to be a restroom location"). Where a floor has a toilet, or a table
// to sit at, it stands on a square of its own: it's on the map, it's walked
// to, and cards are played at it. Each square follows from the floor itself,
// so a game begun before them gets them when it's opened.

func toiletID(floor string) string { return floor + "/toilet" }
func tableID(floor string) string  { return floor + "/table" }

// addComforts stands a toilet and a washstand in every home and workplace with the room, and
// a table in houses and wherever people sit down to eat or drink.
func (b *Town) addComforts() {
	taken := map[CellPosition]bool{}
	for _, e := range b.Entities {
		if e.Kind != Actor && !e.Gone && e.Placement.HolderID == "" {
			taken[e.Placement.Cell] = true
		}
	}
	for _, s := range b.Stairs {
		taken[s.Foot], taken[s.Head] = true, true
	}
	if b.Home != nil {
		b.comfort(b.Home.FloorID, b.Home.Cells, b.livingSquare(b.Home), b.Home.Kind == houseHome, "home", taken)
	}
	for i := range b.Homes {
		h := &b.Homes[i]
		b.comfort(h.FloorID, h.Cells, b.livingSquare(h), h.Kind == houseHome, "home", taken)
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.isGraveyard(bz) {
			continue // Out of doors.
		}
		kind := bz.Kind
		if b.isWorkplace(bz) {
			kind = b.workplaceKind()
		}
		b.comfort(bz.FloorID, bz.Cells, bz.Entry, slices.Contains(tableKinds, kind) || b.diningTable(bz), kind, taken)
	}
}

// comfort puts the toilet in a floor's far corner, and then the table where
// there's most room round it. A floor with no square left goes without.
func (b *Town) comfort(floor string, cells [][]TownCell, entry CellPosition, table bool, place string, taken map[CellPosition]bool) {
	has := func(id string) bool { _, ok := b.Entities[id]; return ok }
	noDrain, dry := b.floorLacks(floor, fitDrain), b.floorLacks(floor, fitWater) // building_fit.go
	if (noDrain || has(toiletID(floor))) && (dry || has(washstandID(floor))) {
		return
	}
	table = table && !has(toiletID(floor)) // It came with the toilet, if there was room.
	var free []CellPosition
	open := func(x, y int) bool {
		return y >= 0 && y < len(cells) && x >= 0 && x < len(cells[y]) && !cells[y][x].Wall
	}
	for y, row := range cells {
		for x := range row {
			if at := (CellPosition{FloorID: floor, X: x, Y: y}); open(x, y) && at != entry && !taken[at] {
				free = append(free, at)
			}
		}
	}
	if len(free) == 0 {
		return
	}
	most := func(score func(CellPosition) int) CellPosition {
		best := free[0]
		for _, at := range free[1:] {
			if score(at) > score(best) {
				best = at
			}
		}
		taken[best] = true
		free = slices.DeleteFunc(free, func(c CellPosition) bool { return c == best })
		return best
	}
	stand := func(id, name, detail string, at CellPosition) {
		b.Entities[id] = SpatialEntity{Name: name, Kind: Bench, CloseDetail: detail, Placement: Placement{Cell: at}}
	}
	words := func(id, fallback string) string {
		return b.lineAt(id, fallback, nil, wordMoment{stable: true, key: floor, place: place})
	}
	if !noDrain && !has(toiletID(floor)) {
		name := b.toiletWord()
		if place != "home" { // Away from home it's a little room behind a door, not furniture in the bank (owner, 25 December 2026).
			name = b.fillPhrase("toilet-public", "door to the "+name, map[string]string{"toilet": name})
		}
		stand(toiletID(floor), name, words("toilet-detail", "kept clean, with a bolt on the door"),
			most(func(c CellPosition) int { return manhattanDistance(c, entry) }))
	}
	if table && len(free) > 0 {
		stand(tableID(floor), words("sitting-table-name", "table"), words("sitting-table-detail", "chairs pulled up all round it"),
			most(func(c CellPosition) int {
				room := 0
				for _, d := range [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
					if open(c.X+d[0], c.Y+d[1]) {
						room++
					}
				}
				return room
			}))
	}
	if by := b.Entities[toiletID(floor)].Placement.Cell; len(free) > 0 && !dry && !has(washstandID(floor)) {
		stand(washstandID(floor), words("washstand-name", "washstand"), words("washstand-detail", "a round mirror hangs over it"),
			most(func(c CellPosition) int { return -manhattanDistance(c, by) })) // By the toilet (washing.go).
	}
}

// validComfort is whether a toilet or a table stands on the floor it's for.
func (b *Town) validComfort(id string, e SpatialEntity) bool {
	floor := e.Placement.Cell.FloorID
	return (id == songPlayerID(floor) && e.Songs != nil || id == toiletID(floor) || id == washstandID(floor) || id == tableID(floor) && strings.Contains(strings.ToLower(e.Name), "table")) && b.isFloorCell(e.Placement.Cell)
}

// toiletRoom is the toilet on the floor this square is on, or downstairs in a
// house, if it can be seen and walked to.
func (b *Town) toiletRoom(at CellPosition) (CellPosition, bool) {
	floor := at.FloorID
	if h := b.homeAt(at); h != nil {
		floor = h.FloorID
	} else if bz := b.businessAt(at); bz != nil {
		floor = bz.FloorID
	}
	e, ok := b.Entities[toiletID(floor)]
	return e.Placement.Cell, ok
}

// toiletStep is the next square on the way to the toilet here, if there's
// any way left to go.
func (b *Town) toiletStep(at CellPosition) (CellPosition, Direction, bool) {
	room, ok := b.toiletRoom(at)
	if !ok || inReach(at, room) {
		return CellPosition{}, "", false
	}
	return b.routeStep(at, func(c CellPosition) bool { return inReach(c, room) })
}

// tableStep is the next square on the way to the table on this floor.
func (b *Town) tableStep(at CellPosition) (Direction, bool) {
	e, ok := b.Entities[tableID(at.FloorID)]
	if !ok || inReach(at, e.Placement.Cell) {
		return "", false
	}
	_, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, e.Placement.Cell) })
	return dir, ok
}

// sitMessage says what someone sits down on: the chair or the table in
// reach, the bed at home, or whatever the place has.
func (b *Town) sitMessage(id string) string {
	e := b.Entities[id]
	at := e.Placement.Cell
	plain := b.phrase("rest-begin", "You sit down to rest.")
	if e.HeldUntil > 0 {
		return plain
	}
	home := b.homeAt(at)
	if home != nil {
		if seat, ok := b.Entities[home.FloorID+"/seat"]; ok && inReach(at, seat.Placement.Cell) {
			on := "on"
			if strings.HasPrefix(seat.Name, "arm") {
				on = "in"
			}
			return b.fillPhrase("rest-in-seat", "You sit down {on} the {seat} to rest.", map[string]string{"on": on, "seat": seat.Name})
		}
	}
	table, ok := b.Entities[tableID(at.FloorID)]
	if ok && inReach(at, table.Placement.Cell) {
		return b.fillPhrase("rest-at-table", "You pull out a chair and sit down at the {table}.", map[string]string{"table": table.Name})
	}
	if spot, ok := b.tableSpot(); ok && inReach(at, spot.Cell) {
		return b.fillPhrase("rest-at-table", "You pull out a chair and sit down at the {table}.", map[string]string{"table": "table"})
	}
	if home == b.Home && home != nil {
		if bed, ok := b.Entities[b.worldPrefix()+"bed"]; ok && inReach(at, bed.Placement.Cell) {
			return b.fillPhrase("rest-on-bed", "You sit down on the edge of the {bed}.", map[string]string{"bed": bed.Name})
		}
	}
	switch {
	case home != nil:
		return b.phrase("rest-in-home", plain)
	case b.outdoors(at):
		return b.phrase("rest-outdoors", plain)
	}
	return b.phrase("rest-indoors", plain)
}
