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
	switch {
	case b.atHome(at):
		start := b.outingStart(id, day)
		if e.VisitedDay < day && minute >= start && minute < start+outingWindow && b.bakeryOpen(tick) {
			return act(Proposal{Action: ActionGoOut})
		}
		return spatialEffect{}
	case b.inPlace(at, b.InteriorID) && e.VisitedDay < day:
		// Arriving: they stay a while from now.
		e.VisitedDay, e.VisitUntil = day, tick+b.visitLength(id, day)
		b.Entities[id] = e
		return spatialEffect{}
	case b.inPlace(at, b.InteriorID) && tick < e.VisitUntil && b.bakeryOpen(tick):
		return spatialEffect{}
	case e.VisitedDay < day && b.bakeryOpen(tick):
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: b.InteriorID}})
	}
	return act(Proposal{Action: ActionGoHome})
}

// advanceTownsfolk lets each townsperson take their turn, in order.
func (b *Bakery) advanceTownsfolk(primary Event, events []Event, heard []heardSound, clock *Timeline) ([]Event, []heardSound, error) {
	if b.ContentVersion < outingVersion {
		return events, heard, nil
	}
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if id == primary.ActorID {
			continue
		}
		effect := b.townsfolkTurn(primary.Scope, id, clock.Tick())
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

