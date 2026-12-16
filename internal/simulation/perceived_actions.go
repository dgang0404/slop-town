// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"net/url"
	"slices"
)

// A destination needs a visible entrance, a remembered visit, or an exit
// from the space the character occupies. Listing actions never teaches a place.
func (b *Town) perceivedDestinations(view Observation) []string {
	actor := b.Entities[view.ObserverID]
	prefix := url.PathEscape(b.WorldID) + "/"
	var places []string
	if view.hasTarget(b.streetDoorID()) || slices.Contains(actor.Places, b.InteriorID) {
		places = append(places, b.InteriorID)
	}
	at := actor.Placement.Cell
	if view.hasTarget(b.streetDoorID()) || at.FloorID != b.FloorID || b.cellAt(at).SpaceID == b.StreetID {
		places = append(places, b.StreetID)
	}
	if view.hasTarget(prefix+"workroom-door") || slices.Contains(actor.Places, prefix+"workroom") {
		places = append(places, prefix+"workroom")
	}
	for _, shop := range b.Businesses {
		if b.isWorkplace(&shop) {
			continue // Listed above.
		}
		if view.hasTarget(shop.Door) || at.FloorID == shop.FloorID || slices.Contains(actor.Places, shop.FloorID) {
			places = append(places, shop.FloorID)
		}
	}
	return places
}
