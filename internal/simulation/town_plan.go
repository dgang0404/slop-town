// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// TownPlan is the town as the character knows it, for a client to draw as a
// small map (the owner's requests, 13 and 14 December 2026). It holds what the
// town map lists in words (town_map.go): the streets, which are signposted,
// the sports field at the end of the main one, the numbered places the
// character has been into, their own home, and where they are. It shows
// nobody else, and no shop or house they haven't been into.
type TownPlan struct {
	Width   int          `json:"width"`
	Height  int          `json:"height"`
	Rows    []string     `json:"rows"` // North to south: ' ' nothing, '.' a street, ':' one with nothing on it the character knows yet.
	Places  []PlanPlace  `json:"places"`
	Streets []PlanPlace  `json:"streets"`          // Each street's name, at its first square.
	Travel  bool         `json:"travel,omitempty"` // Fast travel is allowed, by a place's number.
	You     PlanPosition `json:"you"`              // Where the character is, or the door of the place they're in.
}

// PlanPlace is a named place on the plan: Kind is "workplace", "business",
// "your home", "field" or "street". Tag is its number on the town map, and
// Here is the character being in it.
type PlanPlace struct {
	PlanPosition
	Tag  string `json:"tag,omitempty"`
	Here bool   `json:"here,omitempty"`
	Kind string `json:"kind"`
	Name string `json:"name,omitempty"`
}

// PlanPosition is a square of the plan, west to east and north to south.
type PlanPosition struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// TownPlan is the plan as this character knows it.
func (c *Coordinator) TownPlan(actorID string) (TownPlan, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.town.TownPlan(actorID)
}

// TownPlan is the plan as this character knows it.
func (b *Town) TownPlan(actorID string) (TownPlan, error) {
	me, ok := b.Entities[actorID]
	if !ok || me.Kind != Actor {
		return TownPlan{}, fmt.Errorf("no character %q", actorID)
	}
	west, east := 0, 0 // How far side streets reach beyond the main floor.
	for _, s := range b.SideStreets {
		if s.West {
			west = max(west, len(s.Cells[1])-s.Corner.X)
		} else {
			east = max(east, s.Corner.X+1+len(s.Cells[1])-len(b.Cells[0]))
		}
	}
	// Side streets are floors of their own, and two can open a row apart, so
	// the plan stretches the main street to give each its own three rows: a
	// sketch of how the streets join, not a survey.
	// Towns laid on one sheet need none of that: every street is where it is.
	rowOf := make([]int, len(b.Cells))
	bottom, y := -1, -1
	for mainY := range b.Cells {
		y++
		if slices.ContainsFunc(b.SideStreets, func(s SideStreet) bool { return s.Corner.Y == mainY }) {
			y = max(y, bottom+2)
			bottom = y + 1
		}
		rowOf[mainY] = y
	}
	plan := TownPlan{Width: west + len(b.Cells[0]) + east, Height: max(y+1, bottom+1)}
	at := func(cell CellPosition) (PlanPosition, bool) {
		if cell.FloorID == b.FloorID && cell.Y >= 0 && cell.Y < len(rowOf) {
			return PlanPosition{X: west + cell.X, Y: rowOf[cell.Y]}, true
		}
		if s := b.sideStreetOn(cell.FloorID); s != nil {
			x := s.Corner.X + 1 + cell.X
			if s.West {
				x = s.Corner.X - len(s.Cells[1]) + cell.X
			}
			return PlanPosition{X: west + x, Y: rowOf[s.Corner.Y] - 1 + cell.Y}, true
		}
		return PlanPosition{}, false
	}
	if len(b.SideStreets) > 0 && b.SideStreets[0].Way != "" {
		least, most := [2]int{0, 0}, [2]int{len(b.Cells[0]) - 1, len(b.Cells) - 1}
		for i := range b.SideStreets {
			s := &b.SideStreets[i]
			for _, end := range []CellPosition{{FloorID: s.FloorID}, {FloorID: s.FloorID, X: len(s.Cells[0]) - 1, Y: len(s.Cells) - 1}} {
				if p, ok := b.sheetOf(end); ok {
					least = [2]int{min(least[0], p[0]), min(least[1], p[1])}
					most = [2]int{max(most[0], p[0]), max(most[1], p[1])}
				}
			}
		}
		plan.Width, plan.Height = most[0]-least[0]+1, most[1]-least[1]+1
		for y := range rowOf {
			rowOf[y] = y - least[1]
		}
		at = func(cell CellPosition) (PlanPosition, bool) {
			p, ok := b.sheetOf(cell)
			return PlanPosition{X: p[0] - least[0], Y: p[1] - least[1]}, ok
		}
	}
	rows := make([][]byte, plan.Height)
	for y := range rows {
		rows[y] = []byte(fmt.Sprintf("%*s", plan.Width, ""))
	}
	put := func(p PlanPosition, c byte) {
		if p.Y >= 0 && p.Y < plan.Height && p.X >= 0 && p.X < plan.Width {
			rows[p.Y][p.X] = c
		}
	}
	known := b.townMap(actorID)
	mark := func(floor string, cells [][]TownCell, street MapStreet) {
		ground := byte('.')
		if !street.Main && !street.Here && len(street.Places) == 0 {
			ground = ':'
		}
		for y, row := range cells {
			for x, cell := range row {
				p, ok := at(CellPosition{FloorID: floor, X: x, Y: y})
				if !ok || cell.Wall {
					continue
				}
				if b.isStreetSpace(floor, cell.SpaceID) {
					put(p, ground)
					if floor == b.FloorID && y > 0 { // The stretched stretch of street above it.
						for gap := rowOf[y-1] + 1; gap < p.Y; gap++ {
							put(PlanPosition{X: p.X, Y: gap}, ground)
						}
					}
				}
			}
		}
	}
	mark(b.FloorID, b.Cells, known.Streets[0])
	for i := range b.SideStreets {
		mark(b.SideStreets[i].FloorID, b.SideStreets[i].Cells, known.Streets[i+1])
	}
	for _, r := range rows {
		plan.Rows = append(plan.Rows, string(r))
	}
	home := false
	for _, street := range known.Streets {
		for _, place := range street.Places {
			front, _, ok := b.placeFront(place.Ref)
			if !ok {
				continue
			}
			p, ok := at(front)
			if !ok {
				continue
			}
			kind := "business"
			switch {
			case place.Ref == homePlace:
				kind, home = "your home", true
			case place.Ref == b.InteriorID || b.businessOn(place.Ref) != nil && b.isWorkplace(b.businessOn(place.Ref)):
				kind = "workplace"
			}
			plan.Places = append(plan.Places, PlanPlace{PlanPosition: p, Tag: place.Tag, Here: place.Here, Kind: kind, Name: place.Name})
		}
	}
	if mine := b.homeOf(actorID); mine != nil && !home {
		if p, ok := at(mine.Outside); ok { // They know where they live, been in yet or not.
			plan.Places = append(plan.Places, PlanPlace{PlanPosition: p, Kind: "your home", Name: "your home"})
		}
	}
	if end, ok := b.sportsField(); ok {
		if p, ok := at(end); ok {
			plan.Places = append(plan.Places, PlanPlace{PlanPosition: p, Kind: "field", Name: "the sports field", Here: me.Placement.Cell == end})
		}
	}
	if first := b.streetPlan(b.streetStations()); len(first.stations) > 0 {
		if p, ok := at(first.stationSquare(0)); ok {
			plan.Streets = append(plan.Streets, PlanPlace{PlanPosition: p, Kind: "street", Name: b.StreetName()})
		}
	}
	for i := range b.SideStreets {
		s := &b.SideStreets[i]
		if p, ok := at(s.mouth()); ok {
			plan.Streets = append(plan.Streets, PlanPlace{PlanPosition: p, Kind: "street", Name: b.sideStreetName(s.Name)})
		}
	}
	plan.Travel = b.FastTravel()
	plan.You = b.planSpot(me.Placement.Cell, at)
	return plan, nil
}

// isStreetSpace reports whether a square of this space is out of doors.
func (b *Town) isStreetSpace(floor, space string) bool {
	return space == b.StreetID || b.sideStreetOn(floor) != nil
}

// planSpot is where someone is on the plan: their square out of doors or
// in the workplace, or the door of the home or business they're in.
func (b *Town) planSpot(cell CellPosition, at func(CellPosition) (PlanPosition, bool)) PlanPosition {
	if p, ok := at(cell); ok {
		return p
	}
	if h := b.homeAt(cell); h != nil {
		if p, ok := at(h.Outside); ok {
			return p
		}
	}
	if bz := b.businessOn(cell.FloorID); bz != nil {
		if p, ok := at(bz.Outside); ok {
			return p
		}
	}
	return PlanPosition{X: -1, Y: -1}
}
