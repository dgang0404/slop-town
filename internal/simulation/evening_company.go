// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A public place to take the air after work. Everyone can go, independently,
// including people who have no interest in courtship. No guest list, match
// search, or knowledge of who else will come.
func (b *Town) eveningCompany(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	minute := b.ClockMinute(tick)
	if minute < tripFrom || minute >= tripLatest || b.isChild(id) || e.TripKind != "" {
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	if e.StrollUntil <= tick {
		day := townDay(tick)
		start := tripFrom + int64(seededSample(b.Seed, "stroll/start/"+id, uint64(day))%tripSpread)
		if minute != start || b.homeAt(at) != b.homeOf(id) || b.grieving(id) || !b.freeForTrip(id) {
			return spatialEffect{}, false
		}
		if m := b.Mystery; m != nil && !m.Done && (m.Victim == id || m.Culprit == id) {
			return spatialEffect{}, false
		}
		chance := b.rangeFor("stroll/"+id, traitMiddle, noticeOutOf) + e.Outgoing + e.Curious + e.Mood
		if b.courtshipFree(id) {
			chance += b.rangeFor("company/"+id, traitMiddle, noticeOutOf)
		}
		if g, ok := b.hoping(id); ok && g.ID == goalLove {
			chance += b.rangeFor("hope/meet/"+id, 5, 20)
		}
		if !b.chance("stroll/go/"+id, uint64(day), 100, int64(chance)) {
			return spatialEffect{}, false
		}
		e.StrollUntil = tick + int64(b.rangeFor("stroll/stay/"+id, tripStayMin, tripStayMax))
		e.EveningAt = b.eveningPlace(id, tick) // favourite_places.go
		b.Entities[id] = e
		b.comeAlong(id, e.StrollUntil, e.EveningAt, tick)
	}
	if b.dueAtWork(id, tick) || b.residentBusy(id, tick) {
		return spatialEffect{}, false
	}
	if e.EveningAt != "" {
		if effect, ok := b.eveningThere(id, e, tick, act); ok {
			return effect, true
		}
	}
	if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return act(Proposal{Action: ActionGoOut}), true
	}
	spot := b.hobbySpot("stroll")
	there := func(c CellPosition) bool { return c == spot || inReach(c, spot) }
	if there(at) {
		return spatialEffect{}, true
	}
	next, dir, ok := b.routeStep(at, there)
	if !ok {
		return spatialEffect{}, false
	}
	effect, fail := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, fail == nil
}

// Friends in trouble, people met on a walk and a growing interest can be
// reasons to go looking. Whether they are there is decided on arrival.
func (b *Town) companionToSeek(id string, day int64) string {
	e := b.Entities[id]
	var options []string
	for _, z := range b.sortedActors() {
		r := e.Bonds[z]
		if z == id || r.Estranged || r.RefusedUntil >= day || b.Entities[z].Dead || z == e.Partner || b.homeOf(z) == nil {
			continue
		}
		if r.Rank == 0 && e.DrawnTo[z] == 0 {
			continue
		}
		weight := r.Rank + e.DrawnTo[z] + e.Affection[z]
		if r.Rank > 0 && (b.mourns(z) != "" || b.Entities[z].Mood < 0) {
			weight += e.Warm
		}
		if b.chance("seek/company/"+id+"/"+z, uint64(day), noticeOutOf, int64(weight)) {
			options = append(options, z)
		}
	}
	if len(options) == 0 {
		return ""
	}
	return options[seededSample(b.Seed, "company/who/"+id, uint64(day))%uint64(len(options))]
}
