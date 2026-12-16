// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "net/url"

const enterMessage = "You walk toward the bakery."

func (b *Town) streetDoorID() string {
	if bz := b.workplaceEntry(); bz != nil && bz.Door != "" {
		return bz.Door // workplace_floor.go
	}
	return url.PathEscape(b.WorldID) + "/door"
}

// Entering is going into the workplace as into any shop on the street: from
// its doorstep, through its door, onto its own floor (workplace_floor.go).
func (b *Town) enter(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if bz := b.workplaceEntry(); bz != nil && bz.Door != "" {
		return b.enterBusiness(actorID, actor, bz)
	}
	return spatialEffect{}, b.actionFail("action_unavailable", "fail-no-street-door", "There is no door to go in by here.")
}
