// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
)

// A destination needs a visible entrance, a remembered visit, or an exit
// from the space the character occupies. Listing actions never teaches a place.
func (b *Town) perceivedDestinations(view Observation) []string {
	actor := b.Entities[view.ObserverID]
	var places []string
	if view.hasTarget(b.workplaceDoorID()) || slices.Contains(actor.Places, b.InteriorID) {
		places = append(places, b.InteriorID)
	}
	at := actor.Placement.Cell
	if view.hasTarget(b.workplaceDoorID()) || at.FloorID != b.FloorID || b.cellAt(at).SpaceID == b.StreetID {
		places = append(places, b.StreetID)
	}
	for _, shop := range b.Businesses {
		if b.isWorkplace(&shop) {
			continue // Listed above.
		}
		// The building guide names the public hall even before a first visit.
		// Walking there still has to pass the normal door and route checks.
		publicHall := b.isHall(&shop) && b.builds() && b.openAt(&shop, b.now)
		if publicHall || view.hasTarget(shop.Door) || at.FloorID == shop.FloorID || slices.Contains(actor.Places, shop.FloorID) {
			places = append(places, shop.FloorID)
		}
	}
	return places
}
