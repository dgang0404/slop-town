// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"slices"
)

// Houses that go higher (docs/plans/mods.md, "Size by plot and era"; the owner,
// 24 and 28 December 2026). A plan can take another floor, up to what's usual
// in the town's era. Each is as big as the ground floor and one open space, with
// a stair up from the floor below. It's more work, and the high parts are
// harder, but any walls will do.
const floorGoes = 8 // Goes for each floor put on top.

// eraFloors is how high houses go: one height for the whole town, from these.
var eraFloors = map[string]seededNumber{
	eraHistorical: {"floors of a house, in the past", 2, 3},
	eraPresent:    {"floors of a house", 2, 4},
	eraFuture:     {"floors of a house, in the future", 3, 5},
}

var tallIDs = []string{"build-floors", "build-tall-look", "fail-build-high"}

func (b *Town) highestHouse() int {
	n, ok := eraFloors[cmp.Or(b.Era, eraPresent)]
	if !ok {
		n = eraFloors[eraPresent]
	}
	return b.number(n)
}

// floors is how many a design has: three rooms or more come with an upstairs.
func (p BuildPlan) floors() int {
	if p.Rooms > 2 {
		return 2 + p.Taller
	}
	return 1 + p.Taller
}

// highUp is what working off the ground takes from a check: on the roof, and on
// the walls once they're half way.
func (x *Build) highUp(stage string) int {
	if stage == "roof" || stage == "walls" && 2*x.Goes >= x.Plan.goes() {
		return -x.Plan.Taller
	}
	return 0
}

// aboveID is the floor ID of one of the floors put on top, the lowest first.
func aboveID(h *Home, n int) string { return fmt.Sprintf("%s-above-%d", h.FloorID, n+1) }

// aboveOn is which of the floors on top this is, or -1.
func (h *Home) aboveOn(floor string) int {
	for n := range h.Above {
		if floor == aboveID(h, n) {
			return n
		}
	}
	return -1
}

func (h *Home) abovePlan(n int) (cells [][]TownCell) {
	rows := h.insideRows()
	for range rows {
		row := make([]TownCell, len(rows[0]))
		for x := range row {
			row[x] = TownCell{SpaceID: aboveID(h, n)}
		}
		cells = append(cells, row)
	}
	return cells
}

// raiseFloors puts the floors on top of a house just finished.
func (b *Town) raiseFloors(h *Home, n int) {
	if n == 0 {
		return
	}
	foot := b.cellarSpot(h) // As far as there is from the front door.
	if h.OtherFloorID != "" {
		foot = nil
		for y, row := range h.OtherCells {
			for x, cell := range row {
				at := CellPosition{FloorID: h.OtherFloorID, X: x, Y: y}
				if !cell.Wall && !slices.ContainsFunc(b.Stairs, func(s Stair) bool { return s.Head == at }) {
					foot = &at
				}
			}
		}
	}
	if foot == nil {
		return
	}
	for i := range n {
		h.Above = append(slices.Clip(h.Above), h.abovePlan(i))
		b.Stairs = append(slices.Clip(b.Stairs), Stair{Foot: *foot, Head: CellPosition{FloorID: aboveID(h, i)}})
		foot = &CellPosition{FloorID: aboveID(h, i), X: len(h.Above[i][0]) - 1}
	}
	b.homeIndex, b.floorCache = nil, nil
}

// validAbove checks the floors on top against the plan, with their stairs.
func (b *Town) validAbove(h *Home, p BuildPlan) bool {
	if len(h.Above) != p.Taller {
		return false
	}
	for n, cells := range h.Above {
		below := h.FloorID
		if n > 0 {
			below = aboveID(h, n-1)
		} else if h.OtherFloorID != "" {
			below = h.OtherFloorID
		}
		if !slices.EqualFunc(cells, h.abovePlan(n), slices.Equal[[]TownCell]) || !slices.ContainsFunc(b.Stairs, func(s Stair) bool {
			return s.Foot.FloorID == below && s.Head == CellPosition{FloorID: aboveID(h, n)}
		}) {
			return false
		}
	}
	return true
}

// tallLook is what a house with floors on top looks like from the street.
func (b *Town) tallLook(door string) string {
	h, ok := b.homeBehind(door)
	if !ok || len(h.Above) == 0 {
		return ""
	}
	n := 1 + len(h.Above)
	if h.OtherFloorID != "" {
		n++
	}
	return b.fillPhrase("build-tall-look", "It's {n} floors high.", map[string]string{"n": numberWords(n)})
}
