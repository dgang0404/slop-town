// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Keep the traveller's chosen kind and destination. The usual movement
// proposal resumes next turn, including the last step through the door.
func (b *Town) travelPower(id string, e SpatialEntity, trip Proposal) (Proposal, bool) {
	f := b.fighter(id, e)
	if f.PowerUntil > b.now || f.PowerFrom > b.now || f.Shield < 1 {
		return Proposal{}, false
	}
	var goal CellPosition
	switch {
	case trip.Action == ActionGoHome:
		goal = b.homeOf(id).Outside
	case trip.Args.Target == b.InteriorID:
		goal = b.workplaceDoorstep()
	default:
		shop := b.businessNamed(trip.Args.Target)
		if shop == nil {
			return Proposal{}, false
		}
		goal = shop.Outside
	}
	from := e.Placement.Cell
	if goal.FloorID == "" || from == goal {
		return Proposal{}, false
	}
	p := Proposal{Action: ActionPower}
	switch f.Kind {
	case kindFire:
		return p, fasterPursuit(f, b.now, b.streetSteps(from, goal), b.strides(id))
	case kindGas:
		// Flight is for a leisurely trip, not a shortcut to beat the clock.
		return p, !b.runs(id) && b.streetSteps(from, goal) > 3
	case kindElectric:
		if goal.FloorID != from.FloorID {
			return Proposal{}, false
		}
		remaining := manhattanDistance(from, goal) - b.strides(id)
		if remaining <= 0 {
			return Proposal{}, false
		}
		for _, at := range b.landings(from) {
			if at != goal && b.frontDoorway(at) {
				continue
			}
			if d := manhattanDistance(at, goal); d < remaining {
				p.Args.Target = SquareRef(at.X, at.Y)
				remaining = d
			}
		}
		return p, p.Args.Target != ""
	}
	return Proposal{}, false
}
