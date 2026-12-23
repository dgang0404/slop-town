// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Stopping on a walk (docs/plans/rich-talk.md, "a busier town", piece 2;
// owner, 22 December 2026: "town folk need to do more in general"). Someone
// out on an outing, for a walk, to a shop, to the table or to see someone,
// doesn't only walk: now and then they stop along the street,
// a bug lover to look for bugs by a planter or a wall, anyone who notices
// wildlife to watch for it, by the same rules and checks as on the field
// (bugs.go, wildlife.go). A minute's stop at a time, so the walk goes on.

// strolling reports whether someone is out of doors on an outing of their
// own, free to stop on the way: not heading home, not on shift.
func (b *Town) strolling(id string, e SpatialEntity, tick int64) bool {
	at := e.Placement.Cell
	return e.Outing != "" && e.Outing != outingHome && e.OutingDay == townDay(tick) && !b.onShift(id) &&
		(b.inPlace(at, b.StreetID) || b.sideStreetOn(at.FloorID) != nil)
}

// strollTurn is a stop on the way, if they make one this minute.
func (b *Town) strollTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.strolling(id, e, tick) {
		return spatialEffect{}, false
	}
	if len(b.Bugs) > 0 && b.bugFeeling(id) == bugsLoved &&
		seededSample(b.Seed, "bugs/stroll/"+id, uint64(tick))%uint64(b.numberOf(id, bugLookChanceIn)) == 0 {
		return act(Proposal{Action: ActionBugs}), true
	}
	if b.stopsForWildlife(id, e, tick) {
		return act(b.wildlifeAction(id, e, tick)), true
	}
	return spatialEffect{}, false
}
