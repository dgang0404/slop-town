// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Night places belong to a pack that switches on the theme. A cabaret, a
// club or an inn is a place like any other, with a keeper, hours and a
// table. Townsfolk go out to one of an evening by their nature, mostly to
// the same one, so the same faces are there and come to know each other
// (regulars.go). A couple who both like an evening out go together. Being
// there is not consent to anything. A child is left out. The same for the
// player and the townsfolk. An inn has rooms upstairs (night_rooms.go).

const ThemeNightPlaces = "night-places"

const nightTripKind = "night" // In a townsperson's TripKind, beside the hobbies.

func (b *Town) nightPlaces() bool { return b.allows(ThemeNightPlaces) && b.closeCompany() }

func nightKind(kind string) bool {
	return kind == "cabaret" || kind == "club" || kind == "inn"
}

func (b *Town) wantsNight(id string) bool {
	if !b.nightPlaces() && !b.stageShow() || !b.drinkGrown(id) {
		return false
	}
	if b.rangeFor("night/want/"+id, 0, 10) >= 6 {
		return true
	}
	p := b.Entities[id].Partner // Or they go along with someone who's keen.
	return p != "" && b.drinkGrown(p) && b.rangeFor("night/want/"+p, 0, 10) >= 8
}

// nightKey is what an evening out is drawn from: the person, or the couple
// when both like one.
func (b *Town) nightKey(id string) string {
	if p := b.Entities[id].Partner; p != "" && b.wantsNight(p) {
		return min(id, p) + "+" + max(id, p)
	}
	return id
}

// nightSpots are the places an evening may be spent: the night places, and
// wherever the stage is.
func (b *Town) nightSpots() []string {
	var places []string
	stage := b.stagePlace()
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if !bz.Shut && (b.nightPlaces() && nightKind(bz.Kind) || stage != nil && bz.FloorID == stage.FloorID) {
			places = append(places, bz.FloorID)
		}
	}
	return places
}

// nightPlace is where this grown-up would spend this evening, if the town
// has a place for it: their usual, or now and then another.
func (b *Town) nightPlace(id string, day int64) (string, bool) {
	if !b.wantsNight(id) || b.gameOf(id) != "" {
		return "", false
	}
	places := b.nightSpots()
	if len(places) == 0 {
		return "", false
	}
	key := b.nightKey(id)
	usual := places[seededSample(b.Seed, "night/usual/"+key, 0)%uint64(len(places))]
	if seededSample(b.Seed, "night/change/"+key, uint64(day))%uint64(b.rangeFor("night/habit/"+key, 3, 8)) == 0 {
		usual = places[seededSample(b.Seed, "night/place/"+key, uint64(day))%uint64(len(places))]
	}
	return usual, true
}

// goesOut is whether this evening is one they go out: a seeded few to most.
func (b *Town) goesOut(id string, day int64) bool {
	key := b.nightKey(id)
	return int(seededSample(b.Seed, "night/go/"+key, uint64(day))%100) < b.rangeFor("night/often/"+key, 25, 75)
}

// nightTrip is a townsperson's evening out, after any work: there, a while in
// company, and home.
func (b *Town) nightTrip(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if !b.wantsNight(id) {
		return spatialEffect{}, false
	}
	if m := b.Mystery; m != nil && !m.Done && (id == m.Victim || id == m.Culprit) {
		return spatialEffect{}, false // The night of the crime goes as planned (crime.go).
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	at := e.Placement.Cell
	if e.TripDay != day {
		start := int64(tripFrom) + int64(seededSample(b.Seed, "night/start/"+b.nightKey(id), uint64(day))%tripSpread)
		// From then on rather than at that minute, for those only just home from work.
		if minute < start || minute >= tripLatest || b.homeAt(at) != b.homeOf(id) || b.onShift(id) || b.residentBusy(id, tick) || b.grieving(id) || !b.freeForTrip(id) || !b.goesOut(id, day) {
			return spatialEffect{}, false
		}
		place, ok := b.nightPlace(id, day)
		if !ok || !b.placeOpen(place, tick) {
			return spatialEffect{}, false
		}
		e.TripDay, e.TripKind, e.TripUntil = day, nightTripKind, 0
		b.Entities[id] = e
	}
	if e.TripKind != nightTripKind {
		return spatialEffect{}, false
	}
	place, ok := b.nightPlace(id, day)
	if !ok || e.TripUntil > 0 && tick >= e.TripUntil || !b.placeOpen(place, tick) {
		if b.gameOf(id) != "" {
			return spatialEffect{}, false // A game is played out first.
		}
		e.TripKind, e.TripUntil = "", 0
		b.Entities[id] = e
		if b.homeAt(at) == b.homeOf(id) {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	if at.FloorID != place {
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return act(Proposal{Action: ActionGoOut}), true
		}
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: place}}), true
	}
	if e.TripUntil == 0 {
		e.TripUntil = tick + int64(b.rangeFor("night/stay/"+b.nightKey(id), 60, 150))
		b.Entities[id] = e
	}
	if b.nightTie(id) != "" && b.chance("night/room/"+id, uint64(day), 100, int64(b.rangeFor("night/rooms/"+id, 5, 40))) {
		if effect := act(Proposal{Action: roomActivity}); effect.kind != "" {
			return effect, true // night_rooms.go
		}
	}
	if !e.Seated && seededSample(b.Seed, "night/sit/"+id, uint64(tick))%uint64(b.numberOf(id, tripPractiseOneIn)) == 0 {
		return act(Proposal{Action: ActionRest}), true
	}
	return spatialEffect{}, true
}

// nightTable reports whether a place has a table because a pack made it an
// evening's place.
func (b *Town) nightTable(bz *Business) bool { return slices.Contains(b.nightSpots(), bz.FloorID) }
