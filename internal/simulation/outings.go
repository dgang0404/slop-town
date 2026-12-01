// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
)

// Out and about (docs/plans/procedural-towns.md, step 3). Each day the bakery
// is open, every townsperson goes out once to visit it: they come out of
// their front door, walk up the street and into the bakery, stay a while,
// then walk home and go in. When they set off and how long they stay come
// from the seed, a fresh draw for each person each day.
//
// They do it with the same commands the player has, “go out”, “go into the
// bakery” and “go home”, one step a minute, so the same rules hold: they open
// the bakery door on their way, see and hear what anyone there would, can be
// spoken to and keep a notebook of what they notice. A townsperson who misses
// the hour they meant to set off, or finds the bakery shut, stays home that
// day.
//
// Detail by distance (master design §4.1) costs little here: someone at home
// who isn't due out takes no turn at all.
const (
	outingVersion = 75

	outingEarliest = openingMinute + 30 // 7:30.
	outingLatest   = closingMinute - 90 // 16:30, the last time to set off.
	outingWindow   = 60                 // Minutes after the planned time when they can still set off.
	shortestVisit  = 10
	longestVisit   = 30
)

// outingStart is the minute of the day this townsperson means to set off.
func (b *Bakery) outingStart(id string, day int64) int64 {
	return outingEarliest + int64(seededSample(b.Seed, "outing/start/"+id, uint64(day))%uint64(outingLatest-outingEarliest+1))
}

// visitLength is how many minutes this townsperson stays in the bakery.
func (b *Bakery) visitLength(id string, day int64) int64 {
	return shortestVisit + int64(seededSample(b.Seed, "outing/stay/"+id, uint64(day))%uint64(longestVisit-shortestVisit+1))
}

// townsfolkTurn is one townsperson's move this minute, if they make one.
// A worker goes to work; anyone else spends their outing at the place the
// seed picked for the day.
func (b *Bakery) townsfolkTurn(scope Scope, id string, tick int64) spatialEffect {
	e := b.Entities[id]
	if !e.aware() || b.homeOf(id) == nil {
		return spatialEffect{}
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	act := func(p Proposal) spatialEffect {
		p.Scope = scope
		effect, failure := b.resolveSpatial(id, p)
		if failure != nil {
			return spatialEffect{}
		}
		return effect
	}
	at := e.Placement.Cell
	place, start, until := b.outingPlan(id, day)
	there := b.inPlace(at, place) || at.FloorID == place && b.businessOn(place) != nil
	// A worker goes before opening; a visitor only while the place is open.
	canGo := b.placeOpen(place, tick) || until != 0 && tick < until
	switch {
	case b.atHome(at):
		if e.VisitedDay < day && minute >= start && minute < start+outingWindow && canGo {
			return act(Proposal{Action: ActionGoOut})
		}
		return spatialEffect{}
	case there && e.VisitedDay < day:
		// Arriving: a visitor stays a while from now; a worker until closing.
		e.VisitedDay, e.VisitUntil = day, tick+b.visitLength(id, day)
		if until != 0 {
			e.VisitUntil = until
		}
		b.Entities[id] = e
		return spatialEffect{}
	case there && tick < e.VisitUntil && canGo:
		return spatialEffect{}
	case b.businessAt(at) != nil:
		return act(Proposal{Action: ActionGoOut}) // Out of the shop first, then home.
	case e.VisitedDay < day && canGo:
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: place}})
	}
	return act(Proposal{Action: ActionGoHome})
}

// outingPlan is where this townsperson goes today, the minute they set off,
// and, for a worker, the last tick of their working day (0 for a visit).
func (b *Bakery) outingPlan(id string, day int64) (place string, start, until int64) {
	if bz := b.workplaceOf(id); bz != nil {
		k := b.kindOf(bz)
		// Long enough before opening to walk there, and a few minutes more the seed picks.
		walk := int64(manhattanDistance(b.homeOf(id).Outside, bz.Outside) + 2)
		start = int64(k.Opens*60) - walk - 5 - int64(seededSample(b.Seed, "work/start/"+id, uint64(day))%uint64(workLead-10))
		closing := (day-1)*minutesPerDay + int64(k.Closes*60) - dayStartMinute // The tick of closing time today.
		return bz.FloorID, start, closing
	}
	start = b.outingStart(id, day)
	places := []string{b.InteriorID}
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		k := b.kindOf(bz)
		if start >= int64(k.Opens*60) && start+longestVisit+30 < int64(k.Closes*60) {
			places = append(places, bz.FloorID)
		}
	}
	if len(places) > 1 {
		return places[seededSample(b.Seed, "outing/place/"+id, uint64(day))%uint64(len(places))], start, 0
	}
	return b.InteriorID, start, 0
}

// placeOpen reports whether the bakery or a business is open at this tick.
func (b *Bakery) placeOpen(place string, tick int64) bool {
	if bz := b.businessOn(place); bz != nil {
		return b.openAt(bz, tick)
	}
	return b.bakeryOpen(tick)
}

// advanceTownsfolk lets each townsperson take their turn, in order.
func (b *Bakery) advanceTownsfolk(primary Event, events []Event, heard []heardSound, clock *Timeline) ([]Event, []heardSound, error) {
	if b.ContentVersion < outingVersion {
		return events, heard, nil
	}
	// Their moves are planned at this minute, as the player's are: opening
	// hours and locks depend on it.
	saved := b.now
	b.now = clock.Tick()
	defer func() { b.now = saved }()
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id == primary.ActorID {
			continue
		}
		effect, handled := b.mysteryTurn(primary.Scope, id, clock.Tick()) // The mystery comes first (crime.go).
		if !handled {
			effect = b.townsfolkTurn(primary.Scope, id, clock.Tick())
		}
		if effect.kind == "" {
			continue
		}
		action := primary.child(primary.Sequence+uint64(len(events))+1, id, "spatial", effect.kind, effect.payload)
		if err := b.applySpatial(&action, effect, clock); err != nil {
			return nil, nil, err
		}
		heard = b.soundsDuringAction(heard, primary, action)
		events = append(events, action)
	}
	return events, heard, nil
}

func (b *Bakery) validOuting(id string, e SpatialEntity) error {
	if e.VisitedDay == 0 && e.VisitUntil == 0 {
		return nil
	}
	if b.ContentVersion < outingVersion || !b.isTownsfolk(id) || e.VisitedDay < 0 || e.VisitUntil < 0 {
		return fmt.Errorf("invalid outing for %q", id)
	}
	return nil
}

// townsfolkNames are the names of everyone the seed made, for writing them
// without “the”.
func (b *Bakery) townsfolkNames() []string {
	var names []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		names = append(names, b.Entities[b.TownsfolkID(n)].Name)
	}
	return names
}

