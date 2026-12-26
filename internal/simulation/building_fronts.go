// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
)

// The houses and shops along a street (owner, 23 December 2026, by the
// question tool: "Buildings and memory"). Out of doors, the squares behind a
// front door you can see are drawn as its building, so the street sits
// between houses and shops rather than in blank space. Only what the
// character sees: a building is shown when its door is in sight, and the
// map's memory of it is the client's (tile view). What it is comes from the
// door: someone's house, flats, a shop, or a public building such as the
// school or the station.

// Building kinds, as a client may draw them.
const (
	BuildingHouse  = "house"
	BuildingFlats  = "flats"
	BuildingShop   = "shop"
	BuildingPublic = "public"
	BuildingOther  = "building"
)

// buildingDepth is how many squares back from its door a building is drawn.
const buildingDepth = 2

// ObservedBuilding is a square of a building seen from the street.
type ObservedBuilding struct {
	Door  string `json:"door"`            // The front door it stands behind.
	Kind  string `json:"kind"`            // One of the Building words.
	Name  string `json:"name"`            // As the door is seen: the bookshop, number 6.
	Front bool   `json:"front,omitempty"` // The square right behind the door, where its picture goes.
}

// BeyondBuilding is a square of a building past the edge of the street's
// squares, where a door on the street's edge leads: X and Y run on from the
// street's own, below 0 or past its width and height.
type BeyondBuilding struct {
	X int `json:"x"`
	Y int `json:"y"`
	ObservedBuilding
}

// addBuildings puts the buildings behind the front doors in sight on the
// character's street.
func (v *SquareView) addBuildings(b *Town, actorID string, at CellPosition) {
	if v == nil || !b.inPlace(at, b.StreetID) && b.sideStreetOn(at.FloorID) == nil {
		return
	}
	inGrid := func(c CellPosition) bool {
		return c.Y >= 0 && c.X >= 0 && c.Y < len(v.Squares) && c.X < len(v.Squares[c.Y])
	}
	put := func(c CellPosition, seen ObservedBuilding) {
		if !inGrid(c) {
			if !slices.ContainsFunc(v.Beyond, func(o BeyondBuilding) bool { return o.X == c.X && o.Y == c.Y }) {
				v.Beyond = append(v.Beyond, BeyondBuilding{X: c.X, Y: c.Y, ObservedBuilding: seen})
			}
		} else if !b.isFloorCell(c) && v.Squares[c.Y][c.X].Building == nil {
			v.Squares[c.Y][c.X].Building = &seen
		}
	}
	// Every front first: on a bend, a neighbour's side would cover it.
	type sight struct {
		door CellPosition
		back Direction
		seen ObservedBuilding
	}
	var sights []sight
	for _, id := range b.frontDoors() {
		e, ok := b.Entities[id]
		door := e.Placement.Cell
		if !ok || e.Kind != Door || door.FloorID != at.FloorID || !inGrid(door) || !v.Squares[door.Y][door.X].InSight {
			continue
		}
		back, ok := b.awayFromStreet(door)
		if !ok {
			continue
		}
		kind, name := b.buildingOf(actorID, id)
		seen := ObservedBuilding{Door: id, Kind: kind, Name: name}
		sights = append(sights, sight{door, back, seen})
		seen.Front = true
		put(step(door, back), seen)
	}
	for _, s := range sights {
		across := map[Direction][2]Direction{North: {East, West}, South: {East, West}, East: {North, South}, West: {North, South}}[s.back]
		row := s.door
		for range buildingDepth {
			row = step(row, s.back)
			for _, c := range []CellPosition{row, step(row, across[0]), step(row, across[1])} {
				put(c, s.seen) // Its front is taken already.
			}
		}
	}
}

func step(c CellPosition, d Direction) CellPosition {
	next, _ := c.neighbor(d)
	return next
}

// frontDoors are the doors of the town's homes and businesses, in order.
func (b *Town) frontDoors() []string {
	var doors []string
	if b.Home != nil && b.Home.Door != "" {
		doors = append(doors, b.Home.Door)
	}
	for _, h := range b.Homes {
		if h.Door != "" {
			doors = append(doors, h.Door)
		}
	}
	for i := range b.Businesses {
		if d := b.Businesses[i].Door; d != "" {
			doors = append(doors, d)
		}
	}
	return doors
}

// awayFromStreet is the way from a front door into its building: toward the
// square that isn't street, with street on the other side.
func (b *Town) awayFromStreet(door CellPosition) (Direction, bool) {
	opposite := map[Direction]Direction{North: South, South: North, East: West, West: East}
	for _, d := range []Direction{North, East, South, West} {
		in, _ := door.neighbor(d)
		out, _ := door.neighbor(opposite[d])
		if !b.isFloorCell(in) && b.isFloorCell(out) {
			return d, true
		}
	}
	return "", false
}

// buildingOf is what a front door's building is, and its name as seen from
// the street: the shop's name, a house's number, or the character's own home.
func (b *Town) buildingOf(actorID, door string) (kind, name string) {
	house := func(h *Home) (string, string) {
		kind := BuildingHouse
		if h.Kind == "apartment" && h.Number == 0 {
			kind = BuildingFlats
		}
		switch {
		case b.homeOf(actorID) == h:
			return kind, b.phrase("building-yours", "your home")
		case h.Number > 0:
			return kind, b.fillPhrase("building-number", "number {number}", map[string]string{"number": strconv.Itoa(h.Number)})
		}
		return kind, b.phrase("building-house", "a house")
	}
	if b.Home != nil && b.Home.Door == door {
		return house(b.Home)
	}
	for i := range b.Homes {
		if b.Homes[i].Door == door {
			return house(&b.Homes[i])
		}
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Door == door {
			if bz.Service != nil || b.Law != nil && bz.Kind == b.Law.ID {
				return BuildingPublic, b.shopName(bz)
			}
			return BuildingShop, b.shopName(bz)
		}
	}
	return BuildingOther, b.nameSeenBy(actorID, door)
}
