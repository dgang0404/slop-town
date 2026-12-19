// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// The workplace is a building on the street like any other: an entry in the
// town's businesses, on a plot, with a floor of its own drawn by the seed
// (world generation, round two, owner 16 December 2026: the first corner
// room is gone). What is its own, the bench, the crate, its phone and its
// staff's routine, stands on that floor.

// workplaceSpec is the workplace's inside: one room, with the bench ('p'),
// the supplies ('c') and the phone ('t') against its walls.
var workplaceSpec = interiorSpec{MinWidth: 4, MaxWidth: 7, MinHeight: 3, MaxHeight: 5, Rooms: []roomSpec{
	{Tag: 'W', Fixtures: []byte{'p', 'c', 't'}},
}}

// isWorkplace reports whether a business entry is the workplace.
func (b *Town) isWorkplace(bz *Business) bool {
	return bz != nil && b.InteriorID != "" && bz.FloorID == b.InteriorID
}

// workplaceEntry is the workplace's entry in the town's businesses, or nil.
func (b *Town) workplaceEntry() *Business {
	if b.InteriorID == "" {
		return nil
	}
	return b.businessOn(b.InteriorID)
}

// workplaceBusinessKind is how the workplace reads among the businesses.
func (b *Town) workplaceBusinessKind() BusinessKind {
	job := ""
	if posts := b.staffPosts(); len(posts) > 0 {
		job = posts[0].Role
	}
	return BusinessKind{ID: b.workplaceKind(), Name: strings.TrimPrefix(b.placeName(b.InteriorID), "the "), Job: job,
		Opens: openingMinute / 60, Closes: closingMinute / 60}
}

// addWorkplaceEntry puts the workplace last among the businesses, after the
// law's station, so it takes the next business plot on the street
// (street.go) and the shops keep their places in the list.
func (b *Town) addWorkplaceEntry() {
	b.Businesses = append(b.Businesses, Business{Kind: workplaceSource, FloorID: b.InteriorID})
	b.putWorkforce() // Its people move in (workplace_staff.go).
}

// The workplace's own things, by the slot each fills on its floor. What
// fills each slot comes from the place kind's rows in the catalog
// (room_contents.sql): a workplace's crate and spoon, a pack's florist's own.
const (
	benchSlot    = "bench"    // Where the making is done.
	suppliesSlot = "supplies" // Where deliveries go, and the tool is kept.
	toolSlot     = "tool"     // Starts inside the supplies.
	phoneSlot    = "phone"    // The staff's extensions ring here (phone.go).
)

var workplaceSlots = []string{benchSlot, suppliesSlot, toolSlot, phoneSlot}

// workplaceFixtureID is the thing filling one of the workplace's slots.
func (b *Town) workplaceFixtureID(slot string) string {
	if b.InteriorID == "" {
		return ""
	}
	return b.InteriorID + "/" + slot
}

// furnishWorkplace draws the workplace's floor once its plot is known, and
// stands its kind's things and the staff on it.
func (b *Town) furnishWorkplace(setup TownSetup, clock *Timeline) error {
	bz := b.workplaceEntry()
	if bz == nil {
		return fmt.Errorf("the workplace has no place on the street")
	}
	plan, err := planInterior(b.Seed, "workplace/plan", workplaceSpec)
	if err != nil {
		return err
	}
	bz.Cells = newCellsWide(len(plan.Plan), len(plan.Plan[0]))
	marks := map[byte]CellPosition{}
	for y, row := range plan.Plan {
		for x := range row {
			bz.Cells[y][x] = TownCell{SpaceID: bz.FloorID, Wall: row[x] == '#'}
			if row[x] != '#' && row[x] != '.' {
				marks[row[x]] = CellPosition{FloorID: bz.FloorID, X: x, Y: y}
			}
		}
	}
	bz.Entry, b.PrepCell = marks['e'], marks['p']
	if err := b.addWorkplaceFixtures(setup, clock, map[string]CellPosition{benchSlot: marks['p'], suppliesSlot: marks['c'], phoneSlot: marks['t']}); err != nil {
		return err
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	for _, post := range b.staffPosts() { // Together inside the door, for the morning's check-in.
		id := prefix + post.LocalID()
		e := b.Entities[id]
		e.Placement = Placement{Cell: bz.Entry}
		b.Entities[id] = e
	}
	return nil
}

// addWorkplaceFixtures puts the workplace kind's things in their slots:
// each its own, all four filled, the tool inside the supplies.
func (b *Town) addWorkplaceFixtures(setup TownSetup, clock *Timeline, cells map[string]CellPosition) error {
	if setup.RoomFixtures == nil || clock == nil {
		return fmt.Errorf("missing generation context for the workplace's things")
	}
	fixtures, err := setup.RoomFixtures(b.workplaceKind(), func(role string) uint64 {
		return seededSample(clock.seed, "workplace/"+role, 0)
	})
	if err != nil {
		return err
	}
	for _, fixture := range fixtures {
		id := b.workplaceFixtureID(fixture.Placement)
		if !slices.Contains(workplaceSlots, fixture.Placement) {
			return fmt.Errorf("unknown workplace placement %q", fixture.Placement)
		}
		if _, ok := b.Entities[id]; ok {
			return fmt.Errorf("two things for the workplace's %s", fixture.Placement)
		}
		if err := b.placeRoomFixture(id, fixture, cells[fixture.Placement]); err != nil {
			return err
		}
	}
	for _, slot := range workplaceSlots {
		if _, ok := b.Entities[b.workplaceFixtureID(slot)]; !ok {
			return fmt.Errorf("nothing for the workplace's %s", slot)
		}
	}
	b.SupplyHolder = b.workplaceFixtureID(suppliesSlot)
	supplies := b.Entities[b.SupplyHolder]
	supplies.ProvidesCover = true
	b.Entities[b.SupplyHolder] = supplies
	tool := b.Entities[b.startingUtensilID()]
	tool.Portable, tool.DropSound = true, Clatter // A tool is carried, and clatters when dropped.
	tool.Placement = Placement{HolderID: b.SupplyHolder}
	b.Entities[b.startingUtensilID()] = tool
	return nil
}

// frontCell is the shopfront: the square inside the door, where callers
// arrive and the staff greet them.
func (b *Town) frontCell() CellPosition {
	if bz := b.workplaceEntry(); bz != nil {
		return bz.Entry
	}
	return CellPosition{}
}

// restCell is where the staff rest: the workplace's floor farthest from
// its door, off the bench.
func (b *Town) restCell() CellPosition {
	bz := b.workplaceEntry()
	if bz == nil {
		return CellPosition{}
	}
	best, far := bz.Entry, -1
	for y, row := range bz.Cells {
		for x, cell := range row {
			at := CellPosition{FloorID: bz.FloorID, X: x, Y: y}
			if cell.Wall || at == b.PrepCell {
				continue
			}
			if d := manhattanDistance(at, bz.Entry); d > far {
				best, far = at, d
			}
		}
	}
	return best
}

// workGoal is the station this leg of the routine goes to: the shopfront
// and the bench by turns.
func (b *Town) workGoal(tick, leg int64) CellPosition {
	if (tick-1)/leg%2 == 1 {
		return b.PrepCell
	}
	return b.frontCell()
}

// workplaceDoorstep is the street square in front of the workplace's door.
func (b *Town) workplaceDoorstep() CellPosition {
	if bz := b.workplaceEntry(); bz != nil {
		return bz.Outside
	}
	return CellPosition{}
}

// validWorkplaceFloor checks the workplace's entry: the only one, its
// floor walled all round with every square in reach of the door, the bench
// on it, and its door onto the street.
func (b *Town) validWorkplaceFloor(bz *Business) error {
	entries := 0
	for i := range b.Businesses {
		if b.Businesses[i].Kind == workplaceSource {
			entries++
		}
	}
	if entries != 1 || bz.Kind != workplaceSource || len(bz.Cells) < 3 {
		return fmt.Errorf("invalid workplace entry")
	}
	if err := validWorkforce(bz); err != nil { // workplace_staff.go
		return err
	}
	grid := make([][]byte, len(bz.Cells))
	for y, row := range bz.Cells {
		if len(row) < 3 {
			return fmt.Errorf("invalid workplace floor")
		}
		grid[y] = make([]byte, len(row))
		for x, cell := range row {
			edge := y == 0 || x == 0 || y == len(bz.Cells)-1 || x == len(row)-1
			if cell.SpaceID != bz.FloorID || edge && !cell.Wall {
				return fmt.Errorf("invalid workplace floor")
			}
			grid[y][x] = '.'
			if cell.Wall {
				grid[y][x] = '#'
			}
		}
	}
	if bz.Entry.FloorID != bz.FloorID || !b.isFloorCell(bz.Entry) || !allReached(grid, [2]int{bz.Entry.X, bz.Entry.Y}) {
		return fmt.Errorf("invalid workplace floor")
	}
	if b.PrepCell.FloorID != bz.FloorID || !b.isFloorCell(b.PrepCell) || !b.isFloorCell(bz.Outside) || b.cellAt(bz.Outside).SpaceID != b.StreetID {
		return fmt.Errorf("invalid way into the workplace")
	}
	return nil
}

// dutySpot is where a duty is done: the shopfront for the entrance, the
// bench's square, or a square beside the crate.
func (b *Town) dutySpot(equipment string) CellPosition {
	switch equipment {
	case "entrance":
		return b.frontCell()
	case "bench", "desk", "chair": // The workplace's one station, whatever it's for (job_duty.go).
		return b.PrepCell
	case "supplies":
		crate := b.Entities[b.supplyHolderID()].Placement.Cell
		for _, dir := range []Direction{North, East, South, West} {
			if next, ok := crate.neighbor(dir); ok && b.isFloorCell(next) && next != b.PrepCell {
				return next
			}
		}
		return crate
	}
	return CellPosition{}
}
