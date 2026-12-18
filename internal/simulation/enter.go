// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const enterMessage = "You walk toward the {workplace}."

// workplaceDoorID is the workplace's own door, on its plot
// (workplace_floor.go), or "" in a town without one.
func (b *Town) workplaceDoorID() string {
	if bz := b.workplaceEntry(); bz != nil {
		return bz.Door
	}
	return ""
}

// Entering is going into the workplace as into any shop on the street: from
// its doorstep, through its door, onto its own floor (workplace_floor.go).
func (b *Town) enter(actorID string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	if bz := b.workplaceEntry(); bz != nil && bz.Door != "" {
		return b.enterBusiness(actorID, actor, bz)
	}
	return spatialEffect{}, b.actionFail("action_unavailable", "fail-no-street-door", "There is no door to go in by here.")
}
