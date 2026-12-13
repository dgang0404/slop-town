// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// maxWaitMinutes caps one long wait at half a day of turns.
const maxWaitMinutes = 720

// waitPeriods are the times of day a character can wait for without a clock.
var waitPeriods = []string{"early morning", "morning", "around noon", "afternoon", "evening", "late evening", "night"}

// planWait checks a plain wait, a wait for a number of turns, or a wait until
// a time of day on the minute clock. Each request spends one turn.
func (b *Town) planWait(view Observation, p Proposal) (spatialEffect, *actionFailure) {
	args := p.Args
	rest := args
	rest.Minutes, rest.Until = 0, ""
	switch {
	case p.ByName || rest != (ActionArgs{}) || (args.Minutes != 0 && args.Until != ""):
		return spatialEffect{}, b.invalidRequest("fail-wait-args", "Wait takes a number of minutes or a time of day.")
	case args.Minutes < 0 || args.Minutes > maxWaitMinutes:
		return spatialEffect{}, b.invalidRequest("fail-wait-max-minutes", "You can wait up to 720 minutes at a time.")
	case args.Until != "" && !slices.Contains(waitPeriods, args.Until):
		return spatialEffect{}, b.invalidRequest("fail-wait-until-invalid", "That is not a time of day you can wait for.")
	case args.Until != "" && !b.MinuteClock:
		return spatialEffect{}, b.actionUnavailable("fail-wait-needs-clock", "Without the minute clock, you can only wait a number of turns.")
	case args.Until != "" && b.now > 0 && b.timeOfDay(b.now-1) == args.Until:
		return spatialEffect{}, b.namedActionFail("already_in_state", "fail-wait-already", "It is already "+args.Until+".", map[string]string{"until": args.Until})
	}
	actor := b.Entities[view.ObserverID]
	return spatialEffect{kind: "actor_waited", message: b.waitMessage(), entityID: view.ObserverID, entity: actor}, nil
}

// waitNoticed reports what would make someone stop a long wait this turn:
// being spoken to or introduced to, a letter, a phone call, someone coming
// into view, or voices whose words they can make out.
//
// In a sized town, it also says who came, as “ Ruth Ali comes up to
// you.”, and someone the waiter already knows stops it only by coming right
// up to them (foundation.go).
func (b *Town) waitNoticed(before *Town, scope Scope, actorID string, events []Event, scene Scene, tick int64) (bool, string) {
	if b.addressed(actorID, events) {
		return true, ""
	}
	for _, entry := range b.Notebooks[actorID][len(before.Notebooks[actorID]):] {
		if b.stopsWait(entry, actorID) {
			return true, ""
		}
	}
	earlier, err := before.Observe(scope, actorID)
	if err != nil {
		return false, ""
	}
	for _, t := range scene.Targets {
		if b.sized() && b.isTownsperson(t.Ref) {
			continue // The bakery's own people pottering in and out don't stop a wait (reread.go).
		}
		if b.Entities[t.Ref].Kind != Actor {
			continue
		}
		if b.sized() && b.Entities[t.Ref].Dead && !before.Entities[t.Ref].Dead {
			return true, "" // Someone in sight falls: nobody waits through that (readable.go).
		}
		if b.sized() {
			// Someone coming close stops a wait: new in view or walking up.
			// Far down the street, they're noticed but not worth stopping for (readable.go).
			close := closeEnough
			if b.sized() && b.recognizes(actorID, t.Ref) {
				close = 1 // Someone known passing by doesn't stop it; coming up to you does (foundation.go).
			}
			near := func(at *Town) bool {
				return manhattanDistance(at.Entities[actorID].Placement.Cell, at.Entities[t.Ref].Placement.Cell) <= close
			}
			if near(b) && (!earlier.hasTarget(t.Ref) || !near(before)) {
				if b.sized() && b.isTownsfolk(t.Ref) && b.seeking(t.Ref, tick) == actorID {
					continue // Coming to see you: what they say stops the wait, not their walking up (seek.go).
				}
				if b.sized() {
					name := t.Name // As the waiter sees them.
					if !b.isTownsfolk(t.Ref) {
						name = "the " + name
					}
					if b.hasGrief() && b.homeAt(b.Entities[actorID].Placement.Cell) != nil && !earlier.hasTarget(t.Ref) {
						return true, " " + capitalized(name) + " comes in." // Into the home, not necessarily to you (grief.go).
					}
					if b.sized() && (b.bigTown() || b.onBeat(t.Ref)) && b.isTownsfolk(t.Ref) && !b.isFamily(actorID, t.Ref) && !b.likes(actorID, t.Ref) {
						continue // A busy street: only someone who matters to you stops a wait (long_wait.go).
					}
					if b.sized() && b.isTownsfolk(t.Ref) && !b.catchesPasser(actorID, t.Ref, tick) {
						continue // Going by unnoticed (passing_by.go).
					}
					if b.sized() && b.isTownsfolk(t.Ref) {
						who := capitalized(name) // Out on their day, passing by, not coming to you (passing_by.go).
						return true, " " + b.fillPhrase("wait-passes-by", who+" passes close by.", map[string]string{"Who": who})
					}
					return true, " " + capitalized(name) + " comes up to you."
				}
				return true, ""
			}
			continue
		}
		if !earlier.hasTarget(t.Ref) {
			return true, ""
		}
	}
	return false, ""
}

// stopsWait reports whether a new notebook entry is voices that stop a wait.
func (b *Town) stopsWait(entry NotebookEntry, actorID string) bool {
	if b.sized() && (entry.Action == SightAttack || entry.Action == ActionListen && (entry.Sound == Scuffle || entry.Sound == ShoutForHelp)) {
		return true // A fight, or a shout for help (fight.go).
	}
	if b.sized() && (entry.Action == SightArrest || entry.Action == SightCarried || entry.Action == SightBurial) {
		return true // Someone taken away, in sight (arrest.go; step 11 of food-and-sleep.md).
	}
	if entry.Confessed != "" || entry.Sympathy != "" {
		return true // A confession overheard (confide.go), or sympathy offered nearby (grief.go).
	}
	if b.sized() && entry.Subject != "" && b.isTownsperson(entry.Subject) && entry.Subject != actorID &&
		(entry.Target == "" || b.isTownsperson(entry.Target) && entry.Target != actorID) {
		return false // The bakery's own people chatting among themselves don't stop a wait; the journal keeps it (talk_pause.go).
	}
	if b.sized() && b.isTownsfolk(entry.Subject) && entry.Subject != actorID && b.isTownsfolk(entry.Target) && entry.Target != actorID {
		return false // Nor do townsfolk making small talk (small_talk.go).
	}
	return (entry.Overheard || entry.Aside || entry.Fragment || entry.Heard) && !entry.Murmur && !entry.Missed && !entry.Elsewhere
}

// continueWait decides whether a long wait goes on after this turn.
func (b *Town) continueWait(p Proposal, tick int64, noticed bool, why string) (bool, string) {
	args := p.Args
	reached := args.Until != "" && b.timeOfDay(tick) == args.Until
	switch {
	case args.Minutes <= 1 && args.Until == "":
		return false, ""
	case reached && b.sized():
		return false, "\nIt is " + args.Until + " now." + why // The hour came; whoever came too is still told (foundation.go).
	case noticed:
		return false, "\nYou stop waiting." + why
	case reached:
		return false, "\nIt is " + args.Until + " now."
	}
	return true, ""
}

// addressed reports something this turn meant for the actor: being spoken to,
// introduced to or called, or a letter arriving for them.
func (b *Town) addressed(actorID string, events []Event) bool {
	for _, e := range events {
		switch {
		case e.Kind == "letter_delivered" && e.ActorID == actorID, e.Kind == "actor_released" && e.ActorID == actorID:
			return true
		case e.ActorID == actorID:
		case e.Kind == "actors_conversed" || e.Kind == "actor_introduced" || e.Kind == "call_answered" || e.Kind == "call_missed" || e.Kind == "officer_came" || e.Kind == CameToSee || e.Kind == "actor_attacked" || e.Kind == "actor_arrested":
			if e.Payload.Target == actorID {
				return true
			}
		}
	}
	return false
}

// A busy street (version 261). In a big town someone passes every few
// minutes, and each used to end a wait: fifteen waits to get through a
// morning. There, a townsperson passing by stops a wait only if they matter
// to the one waiting: family, or someone they like. Anyone who speaks to
// them, comes up to them or falls still stops it, as everywhere. From the
// same version a look on a town of several streets says which one you're
// on: “You are on Hollyhock Lane.” (observation.go), and the terminal tells
// a walk's steps briefly (WalksBriefly). And “go home” or “go into” another
// place from inside a shop steps out first: a route keeps to one floor, and
// every shop but the bakery is a floor of its own, so it used to say “You
// can't find your way home from here.” (home.go, travel.go, business.go).
// IsSomeone reports whether ref is a person, as anyone looking can tell.
func (b *Town) IsSomeone(ref string) bool {
	return b != nil && b.Entities[ref].Kind == Actor
}

// WalksBriefly reports whether a walk's steps leave out the doors and people
// passed on the way, in a town of several streets.
func (b *Town) WalksBriefly() bool {
	return b != nil && b.sized() && len(b.SideStreets) > 0
}
