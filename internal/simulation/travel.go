// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
)

// Going into a place in one command (docs/plans/travel.md, owner decision of
// 30 November 2026). “go into the workplace” walks to the way in, opens the door
// if it is shut, and steps through, one turn at a time: every step is an
// ordinary move that takes its time, and residents carry on meanwhile. Being
// spoken to pauses the trip, and the player chooses what to do next; asking
// again carries on from where they stopped. Going home works the same way:
// a walk to the home's entrance, then in.
//
// The same rules hold for residents, though their routines don't use it yet.

// placeName is how a place reads in a trip's lines, or "" for no place.
func (b *Town) placeName(space string) string {
	switch space {
	case b.InteriorID:
		return "the " + b.Workplace()
	case b.StreetID:
		return "the street"
	}
	if bz := b.businessOn(space); bz != nil {
		return "the " + b.shopName(bz)
	}
	return ""
}

// doorAt is the door on this square, if there is one.
func (b *Town) doorAt(cell CellPosition) (string, bool) {
	for id, e := range b.Entities {
		if e.Kind == Door && e.Placement.HolderID == "" && e.Placement.Cell == cell {
			return id, true
		}
	}
	return "", false
}

// routeStep is the first step on the shortest walk from start to a square
// that arrived accepts, on start's floor. Doors are on the way, open or not:
// a shut one is opened when the walker reaches it.
func (b *Town) routeStep(start CellPosition, arrived func(CellPosition) bool) (CellPosition, Direction, bool) {
	type step struct {
		at    CellPosition
		first Direction
	}
	blocked := b.blockedByPeople()
	seen := map[CellPosition]bool{start: true}
	queue := []step{{at: start}}
	for i := 0; i < len(queue); i++ {
		for _, dir := range []Direction{North, East, South, West, Up, Down} { // Up and down a stair too (stairs.go).
			next, _ := b.stepFrom(queue[i].at, dir)
			if seen[next] || !b.isFloorCell(next) || (b.frontDoorway(next) || blocked[next]) && !arrived(next) {
				continue // Nobody walks through someone's front doorway on the way somewhere else.
			}
			seen[next] = true
			first := queue[i].first
			if first == "" {
				first = dir
			}
			if arrived(next) {
				firstCell, _ := b.stepFrom(start, first)
				return firstCell, first, true
			}
			queue = append(queue, step{next, first})
		}
	}
	return CellPosition{}, "", false
}

// walkTowards takes one step of a trip: opening a shut door in the way, or
// moving a square.
func (b *Town) walkTowards(actorID string, actor SpatialEntity, next CellPosition, dir Direction, walking, arriving string, arrived bool) (spatialEffect, *actionFailure) {
	if door, ok := b.doorAt(next); ok && !b.Entities[door].Open {
		return b.setOpen(actorID, actor.Placement.Cell, door, true)
	}
	effect, failure := b.move(actorID, actor, dir)
	if failure == nil {
		effect.message = walking
		if arrived {
			effect.message = arriving
		}
	}
	return effect, failure
}

// inPlace reports whether this square is properly inside a place, past its
// doorway.
func (b *Town) inPlace(cell CellPosition, space string) bool {
	if space == b.StreetID && (b.sideStreetOn(cell.FloorID) != nil || b.onTrail(cell) && b.isFloorCell(cell)) {
		return true // A side street is the street too (side_streets.go), and so is the trail out of town (trail.go).
	}
	if space == b.InteriorID {
		return cell.FloorID == b.InteriorID && b.isFloorCell(cell) // Its own floor (workplace_floor.go).
	}
	if cell.FloorID != b.FloorID || b.cellAt(cell).SpaceID != space {
		return false
	}
	_, door := b.doorAt(cell)
	return !door
}

// goInto takes one step of a trip into a place.
func (b *Town) goInto(actorID string, actor SpatialEntity, space string) (spatialEffect, *actionFailure) {
	if b.isOwnWork(space) {
		floor := b.ownWork(actorID)
		if floor == "" {
			return spatialEffect{}, &actionFailure{"action_unavailable", b.jobLine(actorID, "seeking", nil)}
		}
		if b.atHome(actor.Placement.Cell) {
			return b.goOut(actorID, actor) // Out of the door first, then on.
		}
		space = floor
	}
	if bz := b.businessNamed(space); bz != nil {
		return b.enterBusiness(actorID, actor, bz)
	}
	name := b.placeName(space)
	if name == "" || !b.hasSpace(space) {
		return spatialEffect{}, b.invalidRequest("fail-go-into-choices", "You can go into the {workplace} or a shop on the street, out to the street, or home.")
	}
	at := actor.Placement.Cell
	if space == b.StreetID && (b.atHome(at) || b.businessAt(at) != nil) {
		return b.goOut(actorID, actor) // “Go out to the street” from a shop or home goes out.
	}
	if b.atHome(at) {
		return b.goOut(actorID, actor) // Out of the front door first, then on, as to work.
	}
	if b.inPlace(at, space) {
		return spatialEffect{}, b.namedActionFail("already_in_state", "fail-already-in-place", "You are already in "+name+".", map[string]string{"place": name})
	}
	if bz := b.businessAt(at); bz != nil && bz.FloorID != b.FloorID {
		return b.goOut(actorID, actor) // Out of the shop first: a route keeps to one floor (long_wait.go).
	}
	arrived := func(c CellPosition) bool { return b.inPlace(c, space) }
	next, dir, ok := b.routeStep(at, arrived)
	if !ok {
		return spatialEffect{}, b.namedActionFail("route_blocked", "fail-route-into-place", "You can't see a way into "+name+".", map[string]string{"place": name})
	}
	walking, arriving := b.walkTowardMessage(name), b.goIntoPlaceMessage(name)
	if space == b.StreetID {
		walking, arriving = b.headOutsideMessage(), b.stepOntoStreetMessage()
	}
	effect, failure := b.walkTowards(actorID, actor, next, dir, walking, arriving, arrived(next))
	if failure == nil {
		effect.payload.Target = space
	}
	return effect, failure
}

func (b *Town) hasSpace(space string) bool {
	for _, row := range b.Cells {
		for _, cell := range row {
			if cell.SpaceID == space && !cell.Wall {
				return true
			}
		}
	}
	return false
}

// arrivedFor reports whether this trip has reached where it was going.
func (b *Town) arrivedFor(p Proposal, actorID string) bool {
	if p.Action == ActionGoInto && b.isOwnWork(p.Args.Target) {
		p.Args.Target = b.ownWork(actorID)
	}
	at := b.Entities[actorID].Placement.Cell
	p.Args.Target = b.resolveWorkplace(p.Args.Target)
	if p.Action == ActionGoSpot {
		return b.spotReached(actorID, p.Args.Body) // day_blocks.go
	}
	if p.Action == ActionGoField {
		return b.onField(actorID)
	}
	if p.Action == ActionHike {
		return b.hikeOver(actorID) // hiking.go
	}
	if p.Action == ActionGoHome {
		return b.atHome(at)
	}
	if p.Action == ActionTravel {
		front, _, ok := b.placeFront(p.Args.Target)
		return !ok || at == front
	}
	if bz := b.businessNamed(p.Args.Target); bz != nil {
		return at.FloorID == bz.FloorID
	}
	return b.inPlace(at, p.Args.Target)
}

// tripGoesOn reports whether a trip carries on next turn. It goes on until it
// arrives, unless someone spoke to the traveller, which pauses it. The player
// then chooses what to do; asking again picks the trip up where it stopped,
// and doing anything else leaves it.
// isOwnWork reports whether a place asked for is “work”: wherever the one
// going has a job today.
func (b *Town) isOwnWork(space string) bool { return space == url.PathEscape(b.WorldID)+"/work" }

func (b *Town) ownWork(id string) string {
	if floor, _, _, _, ok := b.workShiftOf(id); ok {
		return floor
	}
	if id == b.playerID() && b.PlayerJob != "" {
		return b.InteriorID
	}
	return ""
}

func (b *Town) tripGoesOn(p Proposal, actorID string, interrupted bool, events []Event) (goesOn, paused bool) {
	switch {
	case b.arrivedFor(p, actorID):
		return false, false
	case interrupted || b.addressed(actorID, events) || b.helpCalled(actorID, events):
		return false, true
	}
	return true, false
}

// helpCalled reports whether someone else shouted for help within earshot:
// a walk stops for it (owner, 23 December 2026), as for someone speaking to
// the walker. The same for anyone walking.
func (b *Town) helpCalled(actorID string, events []Event) bool {
	return slices.ContainsFunc(events, func(e Event) bool {
		return e.Kind == "alarm_raised" && e.ActorID != actorID && b.withinEarshot(actorID, e.Payload.Destination, shoutReach)
	})
}
