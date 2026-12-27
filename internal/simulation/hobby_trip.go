// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Hobby trips (the owner's idea, 12 December 2026): small trips in town to
// do a hobby, never out of town. Townsfolk went on one outing a day and spent
// about two-thirds of their waking time at home, so they rarely shared a
// place long enough to talk and friendships drained away.
//
// On some evenings, at a seeded time between 17:00 and 19:30, a townsperson
// at home with nothing else on may go out to practise one of their hobbies.
// The curious and the outgoing go more often. Each hobby has its own spot in
// town, outside one of the businesses and picked by the seed, so people who
// share a hobby gather in the same place. They stay a seeded 45 to 120
// minutes, practising with free moments between, when small talk happens
// (small_talk.go). Then they go home. Anyone can practise there; the player
// goes by choice, like anywhere else. Until a mystery's crime has happened,
// its victim and culprit keep to its plan instead.
const (
	tripFrom, tripSpread     = 17 * 60, 150 // Minutes: the evening a trip may start, from 17:00 to 19:30.
	tripStayMin, tripStayMax = 45, 120      // Minutes at the spot.
	tripLatest               = 21 * 60      // Home by then, whatever.
)

// Seeded: each draws its own (seeded_number.go).
var (
	tripPractiseOneIn = seededNumber{"trip practise one in", 6, 10} // An idle minute at the spot: a one-in-this chance of practising.
)

// tripChance is how likely, in a hundred, this person is to go out on an
// evening: seeded for each person, and more for the curious and outgoing.
func (b *Town) tripChance(id string) int {
	e := b.Entities[id]
	return 10 + int(seededSample(b.Seed, "trip/chance/"+id, 0)%21) + 2*e.Curious + 2*e.Outgoing // About 14 to 70.
}

// hobbySpot is where people go to practise this hobby: in front of a
// business, the same one for everyone in this town.
func (b *Town) hobbySpot(kind string) CellPosition {
	if len(b.Businesses) == 0 {
		return b.streetEnd()
	}
	return b.Businesses[seededSample(b.Seed, "trip/spot/"+kind, 0)%uint64(len(b.Businesses))].Outside
}

// hobbyTrip is this person's move on an evening's hobby trip, or the
// decision to go on one.
func (b *Town) hobbyTrip(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	if len(e.Hobbies) == 0 || e.TripKind == nightTripKind || e.TripKind == turfTripKind || e.TripKind == ringTripKind || e.TripKind == gymTripKind {
		return spatialEffect{}, false
	}
	if m := b.Mystery; m != nil && !m.Done && (id == m.Victim || id == m.Culprit) {
		return spatialEffect{}, false // The night of the crime goes as planned (crime.go).
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	at := e.Placement.Cell
	if e.TripDay != day {
		start := int64(tripFrom) + int64(seededSample(b.Seed, "trip/start/"+id, uint64(day))%tripSpread)
		if minute != start || b.homeAt(at) != b.homeOf(id) || b.onShift(id) || b.residentBusy(id, tick) || b.grieving(id) || e.Outing != "" && e.OutingDay == day && e.VisitedDay < day {
			return spatialEffect{}, false
		}
		e.TripDay, e.TripKind, e.TripUntil = day, "", 0
		if b.chance("trip/go/"+id, uint64(day), uint64(100), int64(b.tripChance(id))) {
			e.TripKind = e.Hobbies[seededSample(b.Seed, "trip/which/"+id, uint64(day))%uint64(len(e.Hobbies))].Kind
		}
		if e.TripKind == "" && !b.isChild(id) && b.lessonPlace(taughtAt(sportsClubKind)[0]) != nil && b.chance("trip/sports/"+id, uint64(day), 100, int64(b.numberOf(id, sportsKeen))) {
			e.TripKind = coachingTripKind // teaching_places.go
		}
		b.Entities[id] = e
		if e.TripKind == "" {
			return spatialEffect{}, false
		}
	}
	if e.TripKind == "" {
		return spatialEffect{}, false
	}
	if e.TripUntil > 0 && tick >= e.TripUntil || minute >= tripLatest {
		e.TripKind, e.TripUntil = "", 0 // Done for the evening.
		b.Entities[id] = e
		if b.homeAt(at) == b.homeOf(id) {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true // Practising.
	}
	if effect, ok := b.lessonCall(id, e.TripKind, act); ok {
		return effect, true // A lesson first (teaching_places.go).
	}
	if e.TripKind == coachingTripKind {
		e.TripKind, e.TripUntil = "", 0 // That's all they came out for.
		b.Entities[id] = e
		if b.homeAt(at) == b.homeOf(id) {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoHome}), true
	}
	if b.homeAt(at) != nil || b.businessAt(at) != nil {
		return act(Proposal{Action: ActionGoOut}), true
	}
	spot := b.hobbySpot(e.TripKind)
	if !(at == spot || inReach(at, spot)) {
		next, dir, ok := b.routeStep(at, func(c CellPosition) bool { return c == spot || inReach(c, spot) })
		if !ok {
			e.TripKind, e.TripUntil = "", 0 // No way there: home instead.
			b.Entities[id] = e
			return act(Proposal{Action: ActionGoHome}), true
		}
		effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
		return effect, failure == nil
	}
	if e.TripUntil == 0 {
		e.TripUntil = tick + int64(tripStayMin) + int64(seededSample(b.Seed, "trip/stay/"+id, uint64(day))%(tripStayMax-tripStayMin+1))
		b.Entities[id] = e
	}
	if args, ok := b.lessonTurn(id, e.TripKind); ok {
		return act(Proposal{Action: ActionLesson, Args: args}), true // coaching.go
	}
	if seededSample(b.Seed, "trip/practise/"+id, uint64(tick))%uint64(b.numberOf(id, tripPractiseOneIn)) == 0 {
		return act(Proposal{Action: hobbyAction(e.TripKind)}), true
	}
	return spatialEffect{}, true // A free moment at the spot.
}

// validHobbyTrip checks the evening's trip: only in a sized town, for one of
// their own hobbies.
func (b *Town) validHobbyTrip(id string, e SpatialEntity) error {
	if e.TripDay == 0 && e.TripKind == "" && e.TripUntil == 0 {
		return nil
	}
	if !b.townsperson(id) || e.TripDay < 1 || e.TripUntil < 0 || e.TripKind == "" && e.TripUntil != 0 ||
		e.TripKind != "" && !b.hasHobby(id, e.TripKind) && e.TripKind != coachingTripKind && !(e.TripKind == nightTripKind && b.wantsNight(id)) && !((e.TripKind == turfTripKind || e.TripKind == ringTripKind || e.TripKind == gymTripKind) && b.brawls()) {
		return fmt.Errorf("invalid hobby trip for %q", id)
	}
	return nil
}

// practiceSeenFor is how long one sighting of someone practising a hobby
// stands for the whole of it: a new session within it isn't news.
var practiceSeenFor = seededNumber{"practice seen for", 90, 3 * 60}

// sawPracticeLately reports whether this witness already saw that person
// practise that hobby a little while ago.
func (b *Town) sawPracticeLately(witness string, seen NotebookEntry) bool {
	entries := b.Notebooks[witness]
	for i := len(entries) - 1; i >= 0 && seen.Tick-entries[i].Tick < b.minutes(practiceSeenFor); i-- {
		if entries[i].Subject == seen.Subject && entries[i].Action == seen.Action {
			return true
		}
	}
	return false
}
