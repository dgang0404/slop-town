// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Laying out the dead (docs/plans/food-and-sleep.md, step 13, first part;
// the owner's decisions of 11 December 2026). Once a body is found, word
// reaches the law, and after a while that the seed draws, an officer who is
// up comes for it. Lying in the street, it's carried home, with the help of
// anyone in the family who is at home; lying at home, the officer comes to
// look it over. Either way it's laid out at home, washed and dressed, where
// people can pay their respects, and it can still be examined there. Anyone
// who sees it carried remembers it, tells it on, and keeps it in their story.
const (
	bearerSoonest = 20  // Minutes after the body is found before an officer can set out…
	bearerLatest  = 150 // …and the latest, drawn from the seed in between.

	BodyCarried                = "body_carried"
	SightCarried    ActionKind = "carried_home" // Seeing an officer carry the dead home.
	carriedFromHome            = "home"         // The body lay at home: looked over and laid out where it was.
)

// bearerDue is when the law first sends someone for the body.
func (b *Town) bearerDue(m Passing) int64 {
	return m.FoundTick + bearerSoonest + int64(seededSample(b.Seed, b.passingKey(m, "laying-out/due"), uint64(m.FoundTick))%uint64(bearerLatest-bearerSoonest+1))
}

// layingOutOn reports whether the dead are carried home and laid out here.
func (b *Town) layingOutOn() bool { return b.station() != nil && b.passings() != nil }

// deadLaidOut reports whether someone dead has been laid out.
func (b *Town) deadLaidOut(id string) bool {
	p, ok := b.deathOf(id)
	return ok && p.LaidOut != 0
}

// sendBearers picks an officer, once the time comes, to fetch each body.
func (b *Town) sendBearers(tick int64) {
	if !b.layingOutOn() {
		return
	}
	for _, p := range b.passings() {
		if !p.Found || p.Bearer != "" || p.Buried != 0 {
			continue
		}
		who := ""
		if p.LaidOut != 0 {
			if b.graveyard() != nil && !b.atGraveyard(p) && tick >= p.FuneralTick-b.minutes(fetchBefore) {
				who = b.fetchBearer(p) // To bring the body to the graveyard (funeral.go).
			}
		} else if tick >= b.bearerDue(p) && b.homeOf(p.Victim) != nil {
			who = b.freeOfficer(p)
		}
		if who != "" {
			p.Bearer = who
			b.setPassing(p)
		}
	}
}

// freeOfficer is an officer who could go for a body now, or "".
func (b *Town) freeOfficer(p Passing) string {
	for _, id := range staffOf(b.station()) {
		e := b.Entities[id]
		if id != b.killerOf(p) && e.aware() && e.HeldUntil == 0 && !b.bearing(id) && !slices.ContainsFunc(b.Callouts, func(c Callout) bool { return c.Officer == id }) {
			return id
		}
	}
	return ""
}

// bearing reports whether someone is already on their way for a body.
func (b *Town) bearing(id string) bool {
	return slices.ContainsFunc(b.passings(), func(p Passing) bool { return p.Bearer == id })
}

// bearTurn is the officer's walk to the body, and carrying it home.
func (b *Town) bearTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	all := b.passings()
	i := slices.IndexFunc(all, func(p Passing) bool { return p.Bearer == id })
	if i < 0 {
		return spatialEffect{}, false
	}
	m := all[i]
	home := b.homeOf(m.Victim)
	at, there := e.Placement.Cell, b.Entities[m.Victim].Placement.Cell
	atHome := b.homeAt(there) == home
	switch {
	case m.LaidOut != 0 && at == home.Outside:
		return b.carryToGraveyard(m, id, e), true // For the funeral (funeral.go).
	case atHome && at == home.Outside, !atHome && at.FloorID == there.FloorID && inReach(at, there):
		return b.carryHome(m, id, e, home, atHome), true
	case b.businessAt(at) != nil || b.atHome(at):
		return act(Proposal{Action: ActionGoOut}), true
	}
	goal := there
	if atHome {
		goal = home.Outside
	}
	next, dir, ok := b.routeStep(at, func(cell CellPosition) bool {
		return cell == goal || !atHome && cell.FloorID == there.FloorID && inReach(cell, there)
	})
	if !ok {
		return spatialEffect{}, true // Waiting for a way through.
	}
	effect, failure := b.walkTowards(id, e, next, dir, "", "", false)
	if failure != nil {
		return spatialEffect{}, true
	}
	return effect, true
}

// carryHome is the officer bringing the body home, or laying it out where
// it lies at home; one of the family who is at home and up helps.
func (b *Town) carryHome(m Passing, id string, e SpatialEntity, home *Home, atHome bool) spatialEffect {
	var helper string
	for _, other := range home.Members {
		o := b.Entities[other]
		if other != m.Victim && other != b.killerOf(m) && o.aware() && o.HeldUntil == 0 && !b.isChild(other) && b.homeAt(o.Placement.Cell) == home {
			helper = other
			break
		}
	}
	verdict := ""
	if atHome {
		verdict = carriedFromHome
	}
	e.Placement, e.Seated = Placement{Cell: home.Outside}, false // Back out on the step afterwards.
	return spatialEffect{kind: BodyCarried, payload: EventPayload{Target: m.Victim, Victim: helper, Destination: b.layingOutPlace(home), Verdict: verdict},
		entityID: id, entity: e}
}

// layingOutPlace is where the dead are laid out: the square at home
// farthest from the door.
func (b *Town) layingOutPlace(h *Home) CellPosition {
	best, far := h.Entry, -1
	for y, row := range h.Cells {
		for x, cell := range row {
			c := CellPosition{FloorID: h.FloorID, X: x, Y: y}
			if !cell.Wall && chebyshev(c, h.Entry) > far {
				best, far = c, chebyshev(c, h.Entry)
			}
		}
	}
	return best
}

// carried applies a body carried home: it's laid out, and those who see
// it remember.
func (b *Town) carried(event Event) {
	next, ok := b.deathOf(event.Payload.Target)
	if event.Kind != BodyCarried || !ok {
		return
	}
	victim := event.Payload.Target
	from := b.Entities[victim].Placement.Cell
	next.Bearer, next.LaidOut = "", event.Tick
	next.FuneralTick = b.funeralTickFor(next, event.Tick) + next.PutBack // funeral.go; later for sloppy papers (undertaker.go)
	if event.Payload.Verdict != carriedFromHome {
		next.FellAt = from // Where it happened, for the telling (crime.go).
	}
	b.setPassing(next)
	entry := NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: event.ActorID, Target: victim, Action: SightCarried}
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for id := range b.Entities {
			if !yield(id) {
				return
			}
		}
	}) {
		e := b.Entities[id]
		if e.Kind != Actor || !e.aware() || id == event.ActorID || e.Placement.Cell.FloorID != from.FloorID || chebyshev(e.Placement.Cell, from) > shoutReach {
			continue
		}
		if view, err := b.sightOf(event.Scope, id); err == nil && (view.hasTarget(event.ActorID) || view.hasTarget(victim)) || id == event.Payload.Victim {
			b.appendSighting(id, entry)
		}
	}
	v := b.Entities[victim]
	v.Placement = Placement{Cell: event.Payload.Destination}
	b.Entities[victim] = v
}

// carriedSeenMessage is the body carried home, or laid out, as an onlooker
// sees it.
func (b *Town) carriedSeenMessage(e Event) string {
	vars := map[string]string{"Name": capitalize(b.theName(e.ActorID)), "name": b.theName(e.Payload.Target), "helper": b.theName(e.Payload.Victim)}
	switch {
	case e.Payload.Verdict == carriedFromHome:
		return b.fillPhrase("dead-laid-out-seen", vars["Name"]+" comes to look "+vars["name"]+" over, and they're laid out at home, washed and dressed.", vars)
	case e.Payload.Victim != "":
		return b.fillPhrase("dead-carried-helped-seen", vars["Name"]+" and "+vars["helper"]+" carry "+vars["name"]+" home, to be laid out.", vars)
	}
	return b.fillPhrase("dead-carried-seen", vars["Name"]+" carries "+vars["name"]+" home, to be laid out.", vars)
}

// carriedPhrase is "Julia Achterberg carry Arjun Walsh home", for reports.
func (b *Town) carriedPhrase(fact NotebookEntry, me, you string) string {
	who, whom := b.personName(fact.Subject), b.personName(fact.Target)
	switch fact.Subject {
	case me:
		who = "me"
	case you:
		who = "you"
	}
	return b.fillPhrase("observed-carried-home", who+" carry "+whom+" home", map[string]string{"who": who, "whom": whom})
}

func (b *Town) validCarriedSighting(owner string, e NotebookEntry) error {
	if _, ok := b.deathOf(e.Target); !ok || b.Entities[e.Subject].Kind != Actor || e.Subject == owner || e.Target == owner {
		return fmt.Errorf("invalid carried sighting for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}

// validLayingOut checks the officer on the way and the laying-out.
func (b *Town) validLayingOut(m Passing) bool {
	if m.Bearer != "" && (!m.Found || m.Buried != 0 || b.Entities[m.Bearer].Kind != Actor ||
		!(m.Bearer == m.PreparedBy && m.LaidOut != 0 || b.station() != nil && slices.Contains(staffOf(b.station()), m.Bearer) || b.graveyard() != nil && b.graveyard().Worker == m.Bearer)) {
		return false
	}
	if m.LaidOut != 0 && (!m.Found || m.LaidOut < m.FoundTick || b.homeOf(m.Victim) == nil) {
		return false
	}
	if at := b.Entities[m.Victim].Placement.Cell; m.LaidOut != 0 && b.homeAt(at) != b.homeOf(m.Victim) && (b.graveyard() == nil || at.FloorID != b.graveyard().FloorID) {
		return false // At home, or brought to the graveyard (funeral.go).
	}
	return m.FellAt == (CellPosition{}) || m.LaidOut != 0 && (!b.ofMystery(m) || b.Mystery.Place == PlaceStreet)
}

var layingOutPhraseIDs = []string{"dead-laid-out-seen", "dead-carried-helped-seen", "dead-carried-seen", "observed-carried-home",
	"journal-saw-carried", "visible-label-laid-out", "visible-state-laid-out"}
