// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Upstairs (varied layouts, piece 3, 17 December 2026). A house has two
// floors: the living room and the pantry downstairs, the bedroom upstairs,
// joined by a stair (stairs.go). Everyone sleeps upstairs, player and
// townsfolk alike: they climb to bed at their bedtime, wake there, and come
// down for breakfast and the day. Going out from upstairs is a walk down
// first. The upstairs floor is part of the home: being on it is being at
// home.

// upMark is the stair's mark in a plan: its foot downstairs, its head upstairs.
const upMark = 'u'

// upstairsOf is the floor ID of a home's upstairs.
func upstairsOf(floor string) string { return floor + "-up" }

// onFloor reports whether this floor is the home's, downstairs or up.
func (h *Home) onFloor(floor string) bool {
	return floor == h.FloorID || h.UpFloorID != "" && floor == h.UpFloorID
}

// floorCells is the home's plan for one of its floors.
func (h *Home) floorCells(floor string) [][]TownCell {
	if h.UpFloorID != "" && floor == h.UpFloorID {
		return h.UpCells
	}
	return h.Cells
}

// planCells lays out one floor from a plan, calling mark for every square
// with something on it.
func planCells(plan [roomHeight]string, floor string, mark func(tile byte, at CellPosition)) [][]TownCell {
	cells := newCells(roomHeight)
	for y, line := range plan {
		for x := range len(line) {
			cells[y][x] = TownCell{SpaceID: floor, Wall: line[x] == '#'}
			if mark != nil && line[x] != '#' && line[x] != '.' {
				mark(line[x], CellPosition{FloorID: floor, X: x, Y: y})
			}
		}
	}
	return cells
}

// stairEnd is where a plan's stair mark is, on this floor.
func stairEnd(plan [roomHeight]string, floor string) (CellPosition, bool) {
	for y, line := range plan {
		for x := range len(line) {
			if line[x] == upMark {
				return CellPosition{FloorID: floor, X: x, Y: y}, true
			}
		}
	}
	return CellPosition{}, false
}

// addUpstairs gives a home of a two-floor kind its upstairs and the stair
// up to it, calling mark for what stands upstairs.
func (b *Town) addUpstairs(h *Home, mark func(tile byte, at CellPosition)) error {
	style := homeStyles[h.Kind]
	if h.UpFloorID != "" { // Built again: the old stair goes.
		b.Stairs = slices.DeleteFunc(b.Stairs, func(s Stair) bool { return s.Head.FloorID == h.UpFloorID })
	}
	h.UpFloorID, h.UpCells = "", nil
	if style.upPlan[0] == "" {
		return nil
	}
	h.UpFloorID = upstairsOf(h.FloorID)
	h.UpCells = planCells(style.upPlan, h.UpFloorID, mark)
	b.homeIndex = nil // The home's floors are looked up afresh (home.go).
	foot, _ := stairEnd(style.plan, h.FloorID)
	head, _ := stairEnd(style.upPlan, h.UpFloorID)
	return b.addStair(foot, head)
}

// validUpstairs checks a home's upstairs against its kind: the plan, and
// the stair joining it to downstairs.
func (b *Town) validUpstairs(h *Home) error {
	if err := b.validHomeLayout(h); err != nil {
		return err
	}
	style := homeStyles[h.Kind]
	if style.upPlan[0] == "" {
		if h.UpFloorID != "" || h.UpCells != nil {
			return fmt.Errorf("invalid upstairs in %s", h.FloorID)
		}
		return nil
	}
	want := planCells(style.upPlan, upstairsOf(h.FloorID), nil)
	if h.UpFloorID != upstairsOf(h.FloorID) || len(h.UpCells) != len(want) {
		return fmt.Errorf("invalid upstairs in %s", h.FloorID)
	}
	for y := range want {
		if len(h.UpCells[y]) != len(want[y]) {
			return fmt.Errorf("invalid upstairs in %s", h.FloorID)
		}
		for x := range want[y] {
			if h.UpCells[y][x] != want[y][x] {
				return fmt.Errorf("invalid upstairs in %s", h.FloorID)
			}
		}
	}
	foot, _ := stairEnd(style.plan, h.FloorID)
	head, _ := stairEnd(style.upPlan, h.UpFloorID)
	if to, ok := b.stairStep(foot, Up); !ok || to != head {
		return fmt.Errorf("no stair up in %s", h.FloorID)
	}
	return nil
}

// bedroom reports whether this square is where a home's sleepers sleep: upstairs in a house, or
// anywhere at home in a one-floor home.
func (h *Home) bedroom(at CellPosition) bool {
	return h.UpFloorID == "" || at.FloorID == h.UpFloorID
}

// homeWalk is a step toward something in one's own home, by the way they
// know rather than by sight, so a wall or a floor between never strands
// them.
func (b *Town) homeWalk(at, thing CellPosition, act func(Proposal) spatialEffect) spatialEffect {
	_, dir, ok := b.routeStep(at, func(c CellPosition) bool { return inReach(c, thing) })
	if !ok {
		return spatialEffect{}
	}
	return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}})
}

// validHomeLayout checks that a home can be lived in: from the door every
// open square, on every floor, can be walked to, so the bed, the larder and
// everything else are always in reach of whoever lives there.
func (b *Town) validHomeLayout(h *Home) error {
	reached := map[CellPosition]bool{h.Entry: true}
	queue := []CellPosition{h.Entry}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		for _, dir := range []Direction{North, East, South, West, Up, Down} {
			if next, ok := b.stepFrom(at, dir); ok && h.onFloor(next.FloorID) && b.isFloorCell(next) && !reached[next] {
				reached[next] = true
				queue = append(queue, next)
			}
		}
	}
	for _, floor := range []string{h.FloorID, h.UpFloorID} {
		if floor == "" {
			continue
		}
		for y, row := range h.floorCells(floor) {
			for x, cell := range row {
				if at := (CellPosition{FloorID: floor, X: x, Y: y}); !cell.Wall && !reached[at] {
					return fmt.Errorf("%s: square %d,%d can't be walked to", floor, x, y)
				}
			}
		}
	}
	return nil
}

// wakingSquare is where someone wakes at home: at the top of the stairs in a
// house, or where they come in in a one-floor home.
func (b *Town) wakingSquare(h *Home) CellPosition {
	if h.UpFloorID != "" {
		if at, ok := stairEnd(homeStyles[h.Kind].upPlan, h.UpFloorID); ok {
			return at
		}
	}
	return h.Entry
}

// homeStairStep is a townsperson's step up to bed or down to the day, inside
// their home.
func (b *Town) homeStairStep(h *Home, at CellPosition, up bool, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	target := h.FloorID
	if up {
		target = h.UpFloorID
	}
	_, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c.FloorID == target })
	if !ok {
		return spatialEffect{}, false
	}
	return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}}), true
}

// comeDown is a townsperson's step downstairs, awake in the bedroom with
// their bedtime not yet come: the day is lived downstairs and out.
func (b *Town) comeDown(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	home := b.homeOf(id)
	if home == nil || home.UpFloorID == "" || e.Placement.Cell.FloorID != home.UpFloorID || e.Asleep || !e.aware() || b.bedDue(id, e, tick) {
		return spatialEffect{}, false
	}
	return b.homeStairStep(home, e.Placement.Cell, false, act)
}
