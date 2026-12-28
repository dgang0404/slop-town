// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Upstairs (varied layouts, piece 3, 17 December 2026). A flat over a shop
// is the other way up: its street door opens on a hall, and the flat, where
// its people live and sleep, is up the stairs. The rule for both: awake, people
// go to the floor they live on; at bedtime, to the floor they sleep on.
//
// Houses. A house has two
// floors: the living room and the pantry downstairs, the bedroom upstairs,
// joined by a stair (stairs.go). Everyone sleeps upstairs, player and
// townsfolk alike: they climb to bed at their bedtime, wake there, and come
// down for breakfast and the day. Going out from upstairs is a walk down
// first. The upstairs floor is part of the home: being on it is being at
// home.

// upMark is the stair's mark in a plan: its foot downstairs, its head upstairs.
const upMark = 'u'

// otherFloorOf is the floor ID of a home's other floor: a house's upstairs, a flat's hall.
func otherFloorOf(h *Home) string {
	if homeStyles[h.Kind].otherBelow {
		return h.FloorID + "-hall"
	}
	return h.FloorID + "-up"
}

// onFloor reports whether this floor is the home's, downstairs or up.
func (h *Home) onFloor(floor string) bool {
	return floor == h.FloorID || h.OtherFloorID != "" && floor == h.OtherFloorID || h.Cellar != nil && floor == cellarID(h) || h.aboveOn(floor) >= 0
}

// floorCells is the home's plan for one of its floors.
func (h *Home) floorCells(floor string) [][]TownCell {
	if h.Cellar != nil && floor == cellarID(h) {
		return h.Cellar // building_cellar.go
	}
	if n := h.aboveOn(floor); n >= 0 {
		return h.Above[n] // building_tall.go
	}
	if h.OtherFloorID != "" && floor == h.OtherFloorID {
		return h.OtherCells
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
	if other := h.OtherFloorID; other != "" { // Built again: the old stair goes.
		b.Stairs = slices.DeleteFunc(b.Stairs, func(s Stair) bool { return s.Head.FloorID == other || s.Foot.FloorID == other })
	}
	h.OtherFloorID, h.OtherCells = "", nil
	if style.otherPlan[0] == "" {
		return nil
	}
	h.OtherFloorID = otherFloorOf(h)
	h.OtherCells = planCells(style.otherPlan, h.OtherFloorID, mark)
	b.homeIndex = nil // The home's floors are looked up afresh (home.go).
	foot, head := homeStairEnds(h)
	return b.addStair(foot, head)
}

// homeStairEnds are the foot and head of a two-floor home's stair: from the
// living room up to the bedroom in a house, from the hall up to the flat.
func homeStairEnds(h *Home) (foot, head CellPosition) {
	style := homeStyles[h.Kind]
	lower, _ := stairEnd(style.plan, h.FloorID)
	upper, _ := stairEnd(style.otherPlan, h.OtherFloorID)
	if style.otherBelow {
		return upper, lower
	}
	return lower, upper
}

// validUpstairs checks a home's upstairs against its kind: the plan, and
// the stair joining it to downstairs.
func (b *Town) validUpstairs(h *Home) error {
	if err := b.validHomeLayout(h); err != nil {
		return err
	}
	style := homeStyles[h.Kind]
	if style.otherPlan[0] == "" {
		if h.OtherFloorID != "" || h.OtherCells != nil {
			return fmt.Errorf("invalid upstairs in %s", h.FloorID)
		}
		return nil
	}
	want := planCells(style.otherPlan, otherFloorOf(h), nil)
	if h.OtherFloorID != otherFloorOf(h) || len(h.OtherCells) != len(want) {
		return fmt.Errorf("invalid upstairs in %s", h.FloorID)
	}
	for y := range want {
		if len(h.OtherCells[y]) != len(want[y]) {
			return fmt.Errorf("invalid upstairs in %s", h.FloorID)
		}
		for x := range want[y] {
			if h.OtherCells[y][x] != want[y][x] {
				return fmt.Errorf("invalid upstairs in %s", h.FloorID)
			}
		}
	}
	foot, head := homeStairEnds(h)
	if to, ok := b.stairStep(foot, Up); !ok || to != head {
		return fmt.Errorf("no stair up in %s", h.FloorID)
	}
	return nil
}

// bedFloor is the floor a home's sleepers sleep on: upstairs in a house,
// the flat itself over a shop, the only floor anywhere else.
func (h *Home) bedFloor() string {
	if h.OtherFloorID != "" && !homeStyles[h.Kind].otherBelow {
		return h.OtherFloorID
	}
	return h.FloorID
}

// bedroom reports whether this square is on the floor the home's sleepers sleep on.
func (h *Home) bedroom(at CellPosition) bool { return at.FloorID == h.bedFloor() }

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
	if !b.validCellar(h) {
		return fmt.Errorf("invalid cellar under %s", h.FloorID)
	}
	floors := []string{h.FloorID, h.OtherFloorID, cellarID(h)}
	for n := range h.Above {
		floors = append(floors, aboveID(h, n))
	}
	for _, floor := range floors {
		if floor == "" || floor == cellarID(h) && h.Cellar == nil {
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

// onOtherFloorHere reports whether a thing or person is on the other floor
// of the home this person is in: out of sight, but known or heard, and
// reached by the stairs.
func (b *Town) onOtherFloorHere(id, target string) bool {
	at := b.Entities[id].Placement.Cell
	h := b.homeAt(at)
	if h == nil || h.OtherFloorID == "" || !validID(target) {
		return false
	}
	pos, err := b.PositionOf(target)
	return err == nil && pos.FloorID != at.FloorID && h.onFloor(pos.FloorID)
}

// livingSquare is where someone comes in on the floor a home is lived on:
// the door in a one-floor home or a house, the top of the stairs in a flat.
func (b *Town) livingSquare(h *Home) CellPosition {
	if h.Entry.FloorID == h.FloorID {
		return h.Entry
	}
	_, head := homeStairEnds(h)
	return head
}

// wakingSquare is where someone wakes at home: at the top of the stairs in a
// house, or where they come in in a one-floor home.
func (b *Town) wakingSquare(h *Home) CellPosition {
	if h.OtherFloorID != "" {
		_, head := homeStairEnds(h) // The top of the stairs: the bedroom, or the flat.
		return head
	}
	return h.Entry
}

// homeStairStep is a townsperson's step up to bed or down to the day, inside
// their home.
func (b *Town) homeStairStep(at CellPosition, target string, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	_, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c.FloorID == target })
	if !ok {
		return spatialEffect{}, false
	}
	return act(Proposal{Action: ActionMove, Args: ActionArgs{Direction: dir}}), true
}

// settleAtHome is a townsperson's step to the floor they live on, awake at
// home on the other one with their bedtime not yet come: down from the
// bedroom in the morning, or up from the hall to the flat on coming in. Not
// on their way out, down to the street door.
func (b *Town) settleAtHome(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	home, at := b.homeOf(id), e.Placement.Cell
	if home == nil || b.homeAt(at) != home || at.FloorID == home.FloorID || e.GoingOut || e.Asleep || !e.aware() || b.bedDue(id, e, tick) {
		return spatialEffect{}, false
	}
	return b.homeStairStep(at, home.FloorID, act)
}
