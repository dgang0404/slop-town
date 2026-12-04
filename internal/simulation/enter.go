// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

const enterMessage = "You walk toward the bakery."

func (b *Bakery) streetDoorID() string { return url.PathEscape(b.WorldID) + "/door" }

// Entering takes the ordinary steps through the open street door, one per
// turn: from beside the door into the doorway, then into the room.
func (b *Bakery) enter(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	doorID := b.streetDoorID()
	door := b.Entities[doorID]
	if door.Kind != Door {
		return spatialEffect{}, &actionFailure{"action_unavailable", "There is no door to go in by here."}
	}
	at, doorway := actor.Placement.Cell, door.Placement.Cell
	if b.atHome(at) {
		return spatialEffect{}, &actionFailure{"action_unavailable", "Go out to the street first."}
	}
	if at != doorway && b.isFloorCell(at) && b.cellAt(at).SpaceID != b.StreetID {
		return spatialEffect{}, &actionFailure{"already_in_state", "You are already inside the bakery."}
	}
	if !inReach(at, doorway) {
		return spatialEffect{}, &actionFailure{"action_unavailable", "You need to be at the " + door.Name + " to go in."}
	}
	if !door.Open {
		return spatialEffect{}, &actionFailure{"movement_blocked", "The " + door.Name + " is closed."}
	}
	for _, dir := range []Direction{North, East, South, West} {
		next, _ := at.neighbor(dir)
		if (at != doorway && next == doorway) ||
			(at == doorway && b.isFloorCell(next) && b.cellAt(next).SpaceID == b.InteriorID) {
			effect, failure := b.move(actorID, actor, dir)
			effect.payload.Target = doorID
			effect.message = enterMessage
			return effect, failure
		}
	}
	return spatialEffect{}, &actionFailure{"route_blocked", "You can't see a way inside."}
}
