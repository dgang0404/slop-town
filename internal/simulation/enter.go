// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

const enterMessage = "You walk toward the bakery."

func (b *Town) streetDoorID() string { return url.PathEscape(b.WorldID) + "/door" }

// Entering takes the ordinary steps through the open street door, one per
// turn: from beside the door into the doorway, then into the room.
func (b *Town) enter(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	doorID := b.streetDoorID()
	door := b.Entities[doorID]
	if door.Kind != Door {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-no-street-door", "There is no door to go in by here.")
	}
	at, doorway := actor.Placement.Cell, door.Placement.Cell
	if b.atHome(at) {
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-go-out-street-first", "Go out to the street first.")
	}
	if at != doorway && b.isFloorCell(at) && b.cellAt(at).SpaceID != b.StreetID {
		return spatialEffect{}, b.actionFail("already_in_state", "fail-already-inside-bakery", "You are already inside the bakery.")
	}
	if !inReach(at, doorway) {
		return spatialEffect{}, b.namedActionFail("action_unavailable", "fail-at-door-enter", "You need to be at the "+door.Name+" to go in.", map[string]string{"name": door.Name})
	}
	if !door.Open {
		return spatialEffect{}, b.namedActionFail("movement_blocked", "fail-door-closed", "The "+door.Name+" is closed.", map[string]string{"name": door.Name})
	}
	for _, dir := range []Direction{North, East, South, West} {
		next, _ := at.neighbor(dir)
		if (at != doorway && next == doorway) ||
			(at == doorway && b.isFloorCell(next) && b.cellAt(next).SpaceID == b.InteriorID) {
			effect, failure := b.move(actorID, actor, dir)
			effect.payload.Target = doorID
			effect.message = b.enterWalkTowardBakeryMessage()
			return effect, failure
		}
	}
	return spatialEffect{}, b.actionFail("route_blocked", "fail-no-way-inside", "You can't see a way inside.")
}
