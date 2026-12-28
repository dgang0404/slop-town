// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
)

// A cellar under a house somebody built, with the building pack
// (docs/plans/mods.md, "Your own rooms"; the owner, 28 December 2026). It's
// dug from their own door like a shed (building_extras.go), and needs nobody's
// leave, but the ground has to be dry. A stair goes down to it from the back of
// the house, there are shelves to keep things on, and nobody sees in from the
// street.
const (
	extraCellar = "cellar"

	cellarDeep = 2 // Rows of squares, the width of the house.
	dampNear   = 4 // Squares from a river that it's too wet to dig in.
)

var cellarIDs = []string{"cellar-dug", "cellar-look", "cellar-shelves", "extra-look-cellar", "fail-cellar-house", "fail-cellar-wet", "fail-cellar-room"}

func cellarID(h *Home) string { return h.FloorID + "-cellar" }

// tooWet reports whether a home stands so near the river that a hole there fills up.
func (b *Town) tooWet(h *Home) bool {
	if h.Outside.FloorID != b.FloorID {
		return false // The river only crosses the main street.
	}
	river := b.streetPlan(b.streetStations()).river
	return river[1] >= river[0] && h.Outside.Y >= river[0]-dampNear && h.Outside.Y <= river[1]+dampNear
}

// cellarSpot is where the stair down would go: a clear square furthest from the
// front door, or nil.
func (b *Town) cellarSpot(h *Home) *CellPosition {
	taken := map[CellPosition]bool{h.Entry: true}
	for _, s := range b.Stairs {
		taken[s.Foot], taken[s.Head] = true, true
	}
	for _, e := range b.Entities {
		if !e.Gone && e.Kind != Actor && e.Placement.HolderID == "" {
			taken[e.Placement.Cell] = true
		}
	}
	for y := len(h.insideRows()) - 1; y >= 0; y-- { // Never in a room built on.
		for x := len(h.Cells[y]) - 1; x >= 0; x-- {
			if at := (CellPosition{FloorID: h.FloorID, X: x, Y: y}); !h.Cells[y][x].Wall && !taken[at] {
				return &at
			}
		}
	}
	return nil
}

// noCellar is why a home can't have one, if it can't.
func (b *Town) noCellar(h *Home) (line, fallback string) {
	switch {
	case !h.built():
		return "fail-cellar-house", "You'd have the floor down. A cellar's for a house you built yourself."
	case b.tooWet(h):
		return "fail-cellar-wet", "You dig down a foot, and it fills with water. It's too near the river."
	case b.cellarSpot(h) == nil:
		return "fail-cellar-room", "There's nowhere clear indoors for the stair to come up."
	}
	return "", ""
}

func (h *Home) cellarPlan() (cells [][]TownCell) {
	for range cellarDeep {
		row := make([]TownCell, len(h.Cells[0]))
		for x := range row {
			row[x] = TownCell{SpaceID: cellarID(h)}
		}
		cells = append(cells, row)
	}
	return cells
}

// raiseCellar opens a finished one under its house.
func (b *Town) raiseCellar(door string) {
	if !b.hasExtra(door, extraCellar) {
		return
	}
	b.Homes = slices.Clone(b.Homes)
	i := slices.IndexFunc(b.Homes, func(h Home) bool { return h.Door == door })
	if i < 0 || b.Homes[i].Cellar != nil {
		return
	}
	h := &b.Homes[i]
	head := b.cellarSpot(h)
	if head == nil { // It's looked for before every hour of digging too (planExtra).
		return
	}
	h.Cellar = h.cellarPlan()
	b.homeIndex, b.floorCache = nil, nil
	b.Stairs = append(slices.Clip(b.Stairs), Stair{Foot: CellPosition{FloorID: cellarID(h)}, Head: *head})
	b.Entities[cellarID(h)+"-shelves"] = SpatialEntity{Kind: Container, Name: b.phrase("cellar-shelves", "cellar shelves"),
		Placement: Placement{Cell: CellPosition{FloorID: cellarID(h), X: len(h.Cellar[0]) - 1}}}
}

// inCellar reports whether a square's down there.
func (h *Home) inCellar(at CellPosition) bool {
	return h.Cellar != nil && at.FloorID == cellarID(h)
}

// validCellar checks that a home has one if it was dug, with its stair.
func (b *Town) validCellar(h *Home) bool {
	if h.Cellar == nil {
		return true
	}
	return h.built() && b.hasExtra(h.Door, extraCellar) && slices.EqualFunc(h.Cellar, h.cellarPlan(), slices.Equal[[]TownCell]) &&
		slices.ContainsFunc(b.Stairs, func(s Stair) bool {
			return s.Foot == CellPosition{FloorID: cellarID(h)} && s.Head.FloorID == h.FloorID
		})
}
