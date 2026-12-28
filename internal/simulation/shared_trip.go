// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// A promise to meet, never a teleport. People can be delayed or stay away.
// A player chooses their own route, with the same meeting test on arrival.
type SharedTrip struct {
	Other, Place, Topic string
	Inside              bool
	Until               int64
}

func (b *Town) freeForTrip(id string) bool {
	e := b.Entities[id]
	return e.WalkWith == nil && !b.dueAtWork(id, b.now) && e.aware() && !e.Dead && e.HeldUntil == 0 && !b.residentBusy(id, b.now) && !b.onShift(id) && (e.OutTogether == nil || e.OutTogether.Until <= b.now)
}
func (b *Town) meetingPlace(a, z string, tick int64) (string, bool) {
	var rooms []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if (slices.Contains(tableKinds, bz.Kind) || b.hostsDining(bz) || bz.Kind == "card-room" || bz.Kind == marketKind) && b.placeOpen(bz.FloorID, tick) && !worksAt(bz, a) && !worksAt(bz, z) {
			rooms = append(rooms, bz.FloorID)
		}
	}
	n := seededSample(b.Seed, "outing/pair/"+min(a, z)+"/"+max(a, z), uint64(townDay(tick)))
	// As often as not, where one of them likes best (favourite_places.go).
	// The same whichever of them asks.
	if fond := b.favouritePlace([]string{min(a, z), max(a, z)}[n%2]); n/2%2 == 0 && slices.Contains(rooms, fond) {
		return fond, true
	}
	if len(rooms) > 0 && n%uint64(len(rooms)+1) != 0 {
		return rooms[(n-1)%uint64(len(rooms))], true
	}
	return b.Businesses[n%uint64(len(b.Businesses))].FloorID, false
}
func (b *Town) invitation(a, z, topic string) DialogueChoice {
	place, inside := b.meetingPlace(a, z, b.now)
	key := "outside"
	if inside {
		key = "inside"
	}
	m := wordMoment{person: a, key: z, tick: b.now}
	where := b.lineAt("social-meet-"+key, "", map[string]string{"place": b.placeName(place)}, m)
	return DialogueChoice{Line: SpeechLine{Intent: "bond", Topic: topic, Tone: "plain"}, Words: b.lineAt("social-"+topic, "", map[string]string{"where": where}, m)}
}
func (b *Town) arrangeTrip(a, z, topic string, tick int64) {
	place, inside := b.meetingPlace(a, z, tick)
	end := tick + int64(b.rangeFor("meet/wait/"+a+"/"+z, tripStayMin, tripStayMax))
	for _, id := range []string{a, z} {
		other := z
		if id == z {
			other = a
		}
		e := b.Entities[id]
		e.OutTogether = &SharedTrip{Other: other, Place: place, Topic: topic, Inside: inside, Until: end}
		b.Entities[id] = e
	}
}
func (b *Town) finishTrip(a, z string, good bool) {
	for _, p := range [][2]string{{a, z}, {z, a}} {
		id, other := p[0], p[1]
		e := b.Entities[id]
		trip := e.OutTogether
		if trip == nil || trip.Other != other {
			continue
		}
		e.OutTogether = nil
		b.Entities[id] = e
		b.changeBond(id, other, func(r *Bond) {
			r.Outings++
			r.LastOuting = trip.Place
			r.Last = townDay(b.now)
			if trip.Topic == "casual" {
				r.LastDate = r.Last
			}
		})
		if good {
			b.warmTo(id, other)
			b.trustMore(id, other)
		} else {
			b.coolTo(id, other)
		}
	}
}
func (b *Town) sharedTripTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	t := e.OutTogether
	if t == nil || tick >= t.Until || b.dueAtWork(id, tick) || b.onShift(id) || b.residentBusy(id, tick) {
		return spatialEffect{}, false
	}
	z := b.Entities[t.Other]
	if z.OutTogether == nil || z.OutTogether.Other != id { // Even if the other has died: nobody has told them.
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	bz := b.businessOn(t.Place)
	if bz == nil {
		return spatialEffect{}, false
	}
	there := func(c CellPosition) bool {
		if t.Inside {
			return c.FloorID == t.Place
		}
		return c == bz.Outside || inReach(c, bz.Outside)
	}
	if t.Topic == toothTrip && there(at) {
		return b.toothTripTurn(id, e, act) // teeth.go
	}
	if there(at) {
		if there(z.Placement.Cell) && z.aware() {
			if inReach(at, z.Placement.Cell) {
				c := b.socialChoice(id, t.Other, "outing", "bond")
				return b.bondExchange(id, t.Other, c), true
			}
			return b.walkUpTo(id, e, z.Placement.Cell)
		}
		return spatialEffect{}, true
	}
	if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return act(Proposal{Action: ActionGoOut}), true
	}
	if t.Inside {
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: t.Place}}), true
	}
	next, dir, ok := b.routeStep(at, there)
	if !ok {
		return spatialEffect{}, false
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	return effect, failure == nil
}

// Workers on a shift day can set out together after work. Leaving home before
// work otherwise starts the commute as soon as the outing ends.
func (b *Town) dueAtWork(id string, tick int64) bool {
	_, _, _, end, ok := b.workShiftOf(id)
	if !ok || b.offWork(id, townDay(tick)) {
		return false
	}
	minute := b.ClockMinute(tick)
	return minute < end
}
