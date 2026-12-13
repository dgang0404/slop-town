// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// TownPlan is the town as a resident knows it, for a client to draw as a
// small map (the owner's request, 13 December 2026): the streets, the
// workplace, every business by name, the houses, which is the character's
// own, and where the character is. Anyone who lives in town knows its streets
// and shop signs. It shows nobody else, and nothing about who lives in the
// other houses: those are things to find out by looking.
type TownPlan struct {
	Width   int          `json:"width"`
	Height  int          `json:"height"`
	Rows    []string     `json:"rows"` // North to south: ' ' nothing, '.' a street, '#' inside the workplace.
	Places  []PlanPlace  `json:"places"`
	Streets []PlanPlace  `json:"streets"` // Each street's name, at its first square.
	You     PlanPosition `json:"you"`     // Where the character is, or the door of the place they're in.
}

// PlanPlace is a named place on the plan: Kind is "workplace", "business",
// "home" or "your home". Name is empty for someone else's house.
type PlanPlace struct {
	PlanPosition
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
	rows := make([][]byte, plan.Height)
	for y := range rows {
		rows[y] = []byte(fmt.Sprintf("%*s", plan.Width, ""))
	}
	put := func(p PlanPosition, c byte) {
		if p.Y >= 0 && p.Y < plan.Height && p.X >= 0 && p.X < plan.Width {
			rows[p.Y][p.X] = c
		}
	}
	mark := func(floor string, cells [][]TownCell) {
		for y, row := range cells {
			for x, cell := range row {
				p, ok := at(CellPosition{FloorID: floor, X: x, Y: y})
				if !ok || cell.Wall {
					continue
				}
				if b.isStreetSpace(floor, cell.SpaceID) {
					put(p, '.')
					if floor == b.FloorID && y > 0 { // The stretched stretch of street above it.
						for gap := rowOf[y-1] + 1; gap < p.Y; gap++ {
							put(PlanPosition{X: p.X, Y: gap}, '.')
						}
					}
				} else {
					put(p, '#')
				}
			}
		}
	}
	mark(b.FloorID, b.Cells)
	for i := range b.SideStreets {
		mark(b.SideStreets[i].FloorID, b.SideStreets[i].Cells)
	}
	for _, r := range rows {
		plan.Rows = append(plan.Rows, string(r))
	}
	doorOr := func(door string, outside CellPosition) (PlanPosition, bool) {
		if e, ok := b.Entities[door]; ok && door != "" {
			if p, ok := at(e.Placement.Cell); ok {
				return p, true
			}
		}
		return at(outside)
	}
	if door, ok := b.Entities[url.PathEscape(b.WorldID)+"/door"]; ok {
		if p, ok := at(door.Placement.Cell); ok {
			plan.Places = append(plan.Places, PlanPlace{PlanPosition: p, Kind: "workplace", Name: "the " + b.workplaceKind()})
		}
	}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if p, ok := doorOr(bz.Door, bz.Outside); ok {
			plan.Places = append(plan.Places, PlanPlace{PlanPosition: p, Kind: "business", Name: "the " + b.shopName(bz)})
		}
	}
	mine := b.homeOf(actorID)
	var homes []*Home
	for i := range b.Homes {
		homes = append(homes, &b.Homes[i])
	}
	if b.Home != nil {
		homes = append(homes, b.Home)
	}
	for _, h := range homes {
		p, ok := doorOr(h.Door, h.Outside)
		if !ok {
			continue
		}
		if h == mine {
			plan.Places = append(plan.Places, PlanPlace{PlanPosition: p, Kind: "your home", Name: "your home"})
		} else if h.Number > 0 {
			plan.Places = append(plan.Places, PlanPlace{PlanPosition: p, Kind: "home"})
		}
	}
	if p, ok := at(CellPosition{FloorID: b.FloorID, X: streetWalk, Y: roomHeight}); ok && len(b.Cells) > roomHeight {
		plan.Streets = append(plan.Streets, PlanPlace{PlanPosition: p, Kind: "street", Name: b.StreetName()})
	}
	for i := range b.SideStreets {
		s := &b.SideStreets[i]
		if p, ok := at(s.mouth()); ok {
			plan.Streets = append(plan.Streets, PlanPlace{PlanPosition: p, Kind: "street", Name: b.sideStreetName(s.Name)})
		}
	}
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
