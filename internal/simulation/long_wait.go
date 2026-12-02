// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// maxWaitMinutes caps one long wait at half a day of turns.
const maxWaitMinutes = 720

// waitPeriods are the times of day a character can wait for without a clock.
var waitPeriods = []string{"early morning", "morning", "around noon", "afternoon", "evening", "late evening", "night"}

// planWait checks a plain wait, a wait for a number of turns, or a wait until
// a time of day on the minute clock. Each request spends one turn.
func (b *Bakery) planWait(view Observation, p Proposal) (spatialEffect, *actionFailure) {
	args := p.Args
	rest := args
	rest.Minutes, rest.Until = 0, ""
	switch {
	case p.ByName || rest != (ActionArgs{}) || (args.Minutes != 0 && args.Until != ""):
		return spatialEffect{}, &actionFailure{"invalid_request", "Wait takes a number of minutes or a time of day."}
	case args.Minutes < 0 || args.Minutes > maxWaitMinutes:
		return spatialEffect{}, &actionFailure{"invalid_request", "You can wait up to 720 minutes at a time."}
	case args.Until != "" && !slices.Contains(waitPeriods, args.Until):
		return spatialEffect{}, &actionFailure{"invalid_request", "That is not a time of day you can wait for."}
	case args.Until != "" && !b.MinuteClock:
		return spatialEffect{}, &actionFailure{"action_unavailable", "Without the minute clock, you can only wait a number of turns."}
	case args.Until != "" && b.now > 0 && b.timeOfDay(b.now-1) == args.Until:
		return spatialEffect{}, &actionFailure{"already_in_state", "It is already " + args.Until + "."}
	}
	actor := b.Entities[view.ObserverID]
	return spatialEffect{kind: "actor_waited", message: "You wait.", entityID: view.ObserverID, entity: actor}, nil
}

// waitNoticed reports what would make someone stop a long wait this turn:
// being spoken to or introduced to, a letter, a phone call, someone coming
// into view, or voices whose words they can make out.
func (b *Bakery) waitNoticed(before *Bakery, scope Scope, actorID string, events []Event, scene Scene) bool {
	if b.addressed(actorID, events) {
		return true
	}
	for _, entry := range b.Notebooks[actorID][len(before.Notebooks[actorID]):] {
		if b.ContentVersion >= talkPauseVersion && entry.Subject != "" && b.isTownsperson(entry.Subject) && entry.Subject != actorID &&
			(entry.Target == "" || b.isTownsperson(entry.Target) && entry.Target != actorID) {
			continue // The bakery's own people chatting among themselves don't stop a wait; the journal keeps it (talk_pause.go).
		}
		if (entry.Overheard || entry.Aside || entry.Fragment || entry.Heard) && !entry.Murmur && !entry.Missed && !entry.Elsewhere {
			return true
		}
	}
	earlier, err := before.Observe(scope, actorID)
	if err != nil {
		return false
	}
	for _, t := range scene.Targets {
		if b.ContentVersion >= rereadVersion && b.isTownsperson(t.Ref) {
			continue // The bakery's own people pottering in and out don't stop a wait (reread.go).
		}
		if b.Entities[t.Ref].Kind != Actor {
			continue
		}
		if b.ContentVersion >= readableVersion && b.Entities[t.Ref].Dead && !before.Entities[t.Ref].Dead {
			return true // Someone in sight falls: nobody waits through that (readable.go).
		}
		if b.ContentVersion >= readableVersion {
			// Someone coming close stops a wait: new in view or walking up.
			// Far down the street, they're noticed but not worth stopping for (readable.go).
			near := func(at *Bakery) bool {
				return manhattanDistance(at.Entities[actorID].Placement.Cell, at.Entities[t.Ref].Placement.Cell) <= closeEnough
			}
			if near(b) && (!earlier.hasTarget(t.Ref) || !near(before)) {
				return true
			}
			continue
		}
		if !earlier.hasTarget(t.Ref) {
			return true
		}
	}
	return false
}

// continueWait decides whether a long wait goes on after this turn.
func (b *Bakery) continueWait(p Proposal, tick int64, noticed bool) (bool, string) {
	args := p.Args
	switch {
	case args.Minutes <= 1 && args.Until == "":
		return false, ""
	case noticed:
		return false, "\nYou stop waiting."
	case args.Until != "" && b.timeOfDay(tick) == args.Until:
		return false, "\nIt is " + args.Until + " now."
	}
	return true, ""
}

// addressed reports something this turn meant for the actor: being spoken to,
// introduced to or called, or a letter arriving for them.
func (b *Bakery) addressed(actorID string, events []Event) bool {
	for _, e := range events {
		switch {
		case e.Kind == "letter_delivered" && e.ActorID == actorID:
			return true
		case e.ActorID == actorID:
		case e.Kind == "actors_conversed" || e.Kind == "actor_introduced" || e.Kind == "call_answered" || e.Kind == "call_missed":
			if e.Payload.Target == actorID {
				return true
			}
		}
	}
	return false
}
