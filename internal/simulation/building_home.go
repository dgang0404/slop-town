// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// The house somebody's built, and moving into it: the building pack
// (docs/plans/mods.md, "Putting a house up"; the owner, 27 December 2026). On
// the last go the door's hung in the street's wall and there's a home behind
// it, with nothing in it at all. Whoever built it can walk in, and moves when
// they like, with everyone they live with. The home they leave goes back to the
// council.
const (
	ActionMoveIn ActionKind = "move_in"

	movedIn = "moved_in"

	builtHome     = "built"      // One room or two, on one floor.
	builtTallHome = "built-tall" // Three or more, with an upstairs.

	flawsToPart = 3 // Flaws that leave a part of it worn, by the end.
)

func init() {
	flat, house := homeStyles[apartmentHome], homeStyles[houseHome]
	homeStyles[builtHome] = homeStyle{plan: flat.plan, bedName: "bed", place: InHouse}
	homeStyles[builtTallHome] = homeStyle{plan: house.plan, otherPlan: house.otherPlan, bedName: "bed", place: InHouse,
		rooms: house.rooms, otherRooms: house.otherRooms, roomPlaces: house.roomPlaces}
}

var builtIDs = []string{"moved-in", "moved-in-household", "fail-move-in-none", "fail-move-in-there", "fail-move-in-already"}

// built reports whether this is a home somebody put up.
func (h *Home) built() bool { return h.Kind == builtHome || h.Kind == builtTallHome }

// builtBy is the house somebody's put up, or nil.
func (b *Town) builtBy(id string) *Home {
	for i := range b.Homes {
		if h := &b.Homes[i]; h.Owner == id && h.built() {
			return h
		}
	}
	return nil
}

// ownRow gives this town its own copy of a street's row of squares, since
// copies of a town share them.
func (b *Town) ownRow(at CellPosition) {
	fresh := func(cells [][]TownCell) [][]TownCell {
		cells = slices.Clone(cells)
		cells[at.Y] = slices.Clone(cells[at.Y])
		return cells
	}
	if at.FloorID == b.FloorID {
		b.Cells = fresh(b.Cells)
		return
	}
	b.SideStreets = slices.Clone(b.SideStreets)
	if s := b.sideStreetOn(at.FloorID); s != nil {
		s.Cells = fresh(s.Cells)
	}
}

// raiseHouse puts the finished house on its plot, empty.
func (b *Town) raiseHouse(id string) {
	x := b.buildOf(id)
	if x == nil || !x.finished() || b.builtBy(id) != nil {
		return
	}
	i := slices.IndexFunc(b.allPlots(), func(p plot) bool { return p.door == x.Door })
	if i < 0 {
		return
	}
	p := b.allPlots()[i]
	h := Home{Kind: builtHome, Owner: id, FloorID: id + "-built", Vacant: true, Number: p.number, Outside: b.outsideOf(p)}
	if x.Plan.Rooms > 2 {
		h.Kind = builtTallHome
	}
	h.Door = h.FloorID + "-door"
	h.Cells = b.homePlan(h.Kind, h.FloorID, &h.Entry)
	b.Stairs = slices.Clone(b.Stairs)
	b.Homes = append(slices.Clip(b.Homes), h)
	b.addUpstairs(&b.Homes[len(b.Homes)-1], nil)
	b.ownRow(p.door)
	b.openDoorway(p)
	b.Entities[h.Door] = SpatialEntity{Kind: Door, Material: x.Plan.Walls, Placement: Placement{Cell: p.door}}
	b.addressesChanged()
	for n, part := range []string{"window", "door", "wall"} { // What wasn't right shows.
		if worse := min(conditionDamaged, (x.Flaws+(2-n))/flawsToPart/(n+1)); worse > conditionWhole {
			b.keepPart(h.Door, part, BrokenPart{Condition: worse})
		}
	}
}

// canMoveIn reports whether somebody's at a house they've built and haven't
// moved into.
func (b *Town) canMoveIn(id string) bool {
	h := b.builtBy(id)
	at := b.Entities[id].Placement
	return h != nil && h.Vacant && b.homeOf(id) != nil && at.HolderID == "" && (h.onFloor(at.Cell.FloorID) || inReach(at.Cell, h.Outside))
}

func (b *Town) planMoveIn(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	refuse := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.phrase(line, fallback)}
	}
	switch h := b.builtBy(id); {
	case h == nil:
		return refuse("fail-move-in-none", "You've no new house to move into.")
	case !h.Vacant:
		return refuse("fail-move-in-already", "You live there already.")
	case !b.canMoveIn(id):
		return refuse("fail-move-in-there", "You'd have to be at the door of it.")
	}
	line := b.phrase("moved-in", "You carry the last of it over, and put your key in your own door. The old place goes back to the council, for somebody who needs it.")
	if len(b.homeOf(id).household()) > 1 {
		line = b.phrase("moved-in-household", "You all carry the last of it over between you, and argue about who's having which corner. The old place goes back to the council, for somebody who needs it.")
	}
	actor.Placement.Cell, actor.HiddenBehind, actor.Seated = b.builtBy(id).Entry, "", false
	return spatialEffect{kind: movedIn, entityID: id, entity: actor, message: line}, nil
}

// moveIn moves somebody and all they live with into the house they built
// (notebook.go).
func (b *Town) moveIn(id string) {
	b.Homes = slices.Clone(b.Homes)
	if b.Home != nil {
		home := *b.Home
		b.Home = &home
	}
	b.residentIndex = nil
	keep, leave := b.builtBy(id), b.homeOf(id)
	household := slices.Clone(leave.household())
	b.carryOver(leave, keep)
	leave.Members, leave.Vacant, leave.Left, leave.Given = nil, true, townDay(b.now), 0
	keep.Vacant = false
	if len(household) > 1 {
		slices.SortStableFunc(household, func(a, z string) int { // The one who built it first.
			return map[bool]int{true: 0, false: 1}[a == id] - map[bool]int{true: 0, false: 1}[z == id]
		})
		keep.Members = household
	}
	b.addressesChanged()
}

// carryOver brings the beds and cupboards, and what's in them, to where
// there's room downstairs. The rest stays, and has to be made again.
func (b *Town) carryOver(from, to *Home) {
	var free []CellPosition
	taken := map[CellPosition]bool{} // A toilet or a washstand put in already.
	for _, e := range b.Entities {
		if e.Kind != Actor && !e.Gone && e.Placement.HolderID == "" {
			taken[e.Placement.Cell] = true
		}
	}
	for y, row := range to.Cells {
		for x, cell := range row {
			at := CellPosition{FloorID: to.FloorID, X: x, Y: y}
			if stairs := slices.ContainsFunc(b.Stairs, func(s Stair) bool { return s.Foot == at || s.Head == at }); !cell.Wall && at != to.Entry && !stairs && !taken[at] {
				free = append(free, at)
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[id]
		if len(free) > 0 && (e.Kind == Bed || e.Kind == Container) && !e.Portable && !e.Gone && e.Placement.HolderID == "" && from.onFloor(e.Placement.Cell.FloorID) {
			e.Placement.Cell, free = free[len(free)-1], free[:len(free)-1]
			b.Entities[id] = e
		}
	}
	b.floorCache = nil // They aren't where they were (observation.go).
}

// validBuilt checks a house somebody put up.
func (b *Town) validBuilt(h *Home) error {
	x := b.buildOf(h.Owner)
	switch {
	case !b.builds() || x == nil || !x.finished() || (h.Kind == builtTallHome) != (x.Plan.Rooms > 2):
		return fmt.Errorf("a house nobody built for %q", h.Owner)
	case h.FloorID != h.Owner+"-built" || h.Door != h.FloorID+"-door" || h.Host != "" || h.Reason != "" || h.Over != "" || h.Post != CellPosition{}:
		return fmt.Errorf("invalid new house for %q", h.Owner)
	case h.Vacant && len(h.Members) > 0 || len(h.Members) == 1 || len(h.Members) > 1 && h.Members[0] != h.Owner:
		return fmt.Errorf("invalid household for %q", h.Owner)
	}
	if h.Vacant {
		return nil
	}
	return b.validHousehold(h.household())
}
