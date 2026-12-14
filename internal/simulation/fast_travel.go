// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Fast travel (docs/plans/travel.md, owner decisions of 30 November 2026).
// The player remembers each entrance they have been through: into the
// bakery, the workroom, or their home. From anywhere, they can fast travel
// to the front of one of those entrances. Following the master design it is
// still a walk on the grid that takes its time and can be interrupted, but
// it takes one command and needs no line of sight. On easy it takes half the
// time, two squares a turn; on medium, one. There is no fast travel from hard
// up, and residents don't fast travel; they walk their own routes.
const homePlace = "home"

// playerID is the town's player.
func (b *Town) playerID() string { return url.PathEscape(b.WorldID) + "/player" }

// travelSquares is how many squares a fast-travel turn covers on this level, or 0 for none.
func (b *Town) travelSquares() int {
	switch b.difficulty() {
	case Easy:
		return 2
	case Medium:
		return 1
	}
	return 0
}

// notePlace remembers an entrance the player has just been through.
// Only towns with homes and fast travel keep them, so older saves replay as
// they always did.
func (b *Town) notePlace(actorID string) {
	if actorID != b.playerID() || b.Home == nil || !b.FastTravel() {
		return
	}
	actor := b.Entities[actorID]
	at := actor.Placement.Cell
	place := ""
	switch {
	case b.atHome(at):
		place = homePlace
	case b.inPlace(at, b.InteriorID):
		place = b.InteriorID
	case b.inPlace(at, url.PathEscape(b.WorldID)+"/workroom"):
		place = url.PathEscape(b.WorldID) + "/workroom"
	case b.sized() && b.businessOn(at.FloorID) != nil:
		place = at.FloorID // A shop, the post office, the station (town_map.go).
	}
	if place == "" || slices.Contains(actor.Places, place) {
		return
	}
	actor.Places = append(slices.Clone(actor.Places), place)
	slices.Sort(actor.Places)
	b.Entities[actorID] = actor
}

// placeFront is the square in front of a place's entrance, where fast travel
// arrives, and how arriving reads.
func (b *Town) placeFront(place string) (CellPosition, string, bool) {
	prefix := url.PathEscape(b.WorldID) + "/"
	switch place {
	case homePlace:
		if b.Home == nil {
			return CellPosition{}, "", false
		}
		if b.homeStyle().underWorkplace {
			return b.Home.Outside, b.arriveBasementStairsMessage(), true
		}
		return b.Home.Outside, b.arriveOutsideHomeMessage(b.Home.Kind), true
	case b.InteriorID:
		front := b.Entities[prefix+"door"].Placement.Cell
		front.X--
		return front, b.arriveOutsideBakeryMessage(), true
	case prefix + "workroom":
		door, ok := b.Entities[prefix+"workroom-door"]
		if !ok {
			return CellPosition{}, "", false
		}
		for _, dir := range []Direction{North, East, South, West} {
			front, _ := door.Placement.Cell.neighbor(dir)
			if b.isFloorCell(front) && b.cellAt(front).SpaceID == b.InteriorID {
				return front, b.arriveOutsideWorkroomMessage(), true
			}
		}
	}
	if bz := b.businessOn(place); bz != nil && b.sized() {
		return bz.Outside, b.arriveOutsidePlaceMessage(b.placeName(place)), true
	}
	return CellPosition{}, "", false
}

// PlaceNames are the places the player can fast travel to, as they read.
func (b *Town) PlaceNames(actorID string) []string {
	var names []string
	for _, place := range b.Entities[actorID].Places {
		switch place {
		case homePlace:
			if b.homeStyle().hosted {
				names = append(names, "home: "+b.theName(b.Home.Host)+"'s basement")
			} else {
				names = append(names, "home: your "+b.Home.Kind)
			}
		default:
			names = append(names, b.placeName(place))
		}
	}
	return names
}

// FastTravel reports whether this town's level allows fast travel.
func (b *Town) FastTravel() bool { return b.travelSquares() > 0 }

// travel takes one turn of fast travel to a remembered place.
func (b *Town) travel(actorID string, actor SpatialEntity, place string) (spatialEffect, *actionFailure) {
	if actorID != b.playerID() {
		return spatialEffect{}, b.actionUnavailable("fail-fast-travel-players", "Only players fast travel.")
	}
	squares := b.travelSquares()
	if squares == 0 {
		level := strings.ReplaceAll(b.difficulty(), "-", " ")
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-fast-travel-level", "There is no fast travel on "+level+".", map[string]string{"level": level})
	}
	place = b.resolveWorkplace(place)
	if !slices.Contains(actor.Places, place) {
		return spatialEffect{}, b.actionUnavailable("fail-fast-travel-unknown", "You haven't been there yet. Type places to see where you can fast travel.")
	}
	front, arriving, ok := b.placeFront(place)
	if !ok {
		return spatialEffect{}, b.actionUnavailable("fail-fast-travel-from-here", "You can't fast travel there from here.")
	}
	at := actor.Placement.Cell
	if at == front {
		return spatialEffect{}, b.actionFail("already_in_state", "fail-already-there", "You are already there.")
	}
	if b.atHome(at) {
		// Leaving home is the first step.
		effect, failure := b.goOut(actorID, actor)
		if failure == nil {
			effect.message = b.travelMakingWayMessage()
			if effect.entity.Placement.Cell == front {
				effect.message = arriving
			}
			effect.payload.Target = place
		}
		return effect, failure
	}
	var effect spatialEffect
	for range squares {
		next, dir, ok := b.routeStep(actor.Placement.Cell, func(c CellPosition) bool { return c == front })
		if !ok {
			if effect.kind == "" {
				return spatialEffect{}, b.actionFail("route_blocked", "fail-route-blocked-travel", "You can't find a way there from here.")
			}
			break
		}
		if door, isDoor := b.doorAt(next); isDoor && !b.Entities[door].Open {
			if effect.kind != "" {
				break // The door waits for the next turn.
			}
			return b.setOpen(actorID, actor.Placement.Cell, door, true)
		}
		step, failure := b.move(actorID, actor, dir)
		if failure != nil {
			if effect.kind == "" {
				return spatialEffect{}, failure
			}
			break
		}
		effect, actor = step, step.entity
		effect.message = b.travelMakingWayMessage()
		if actor.Placement.Cell == front {
			effect.message = arriving
			break
		}
	}
	effect.payload.Target = place
	return effect, nil
}

func (b *Town) validPlaces(id string, e SpatialEntity) error {
	if e.Places == nil {
		return nil
	}
	if id != b.playerID() || len(e.Places) == 0 || b.Home == nil || !b.FastTravel() {
		return fmt.Errorf("invalid places for %q", id)
	}
	for i, place := range e.Places {
		if i > 0 && e.Places[i-1] >= place {
			return fmt.Errorf("invalid places for %q", id)
		}
		if _, _, ok := b.placeFront(place); !ok {
			return fmt.Errorf("invalid place %q for %q", place, id)
		}
	}
	return nil
}
