// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Lies, told well and spotted (docs/plans/murder-mystery.md, step 8). Only a
// lie can slip, so noticing a slip is seeing something real:
//   - Telling it well, and spotting it. Each time someone tells a lie (a
//     made-up rumor, or the culprit's alibi), it's their charm and intellect
//     against the listener's perception: a check (rolls.go) the listener
//     makes, with two more for someone they're family with or like and one
//     more for someone they know. A stranger's face is hard to read.
//   - What they see is the face: the liar glances away. It is kept in the
//     notebook like any expression, and the listener trusts the liar a step
//     less for it. It isn't proof: checking with the witness still is.
//
// The same rules hold for the player, whose own lies can slip in front of a
// sharp-eyed neighbour, and who never sees their own face.
const (
	glancedAway = "glanced_away"
)

// Seeded: each draws its own (seeded_number.go).
var (
	lieHolds = seededNumber{"lie holds", 13, 17} // What a listener has to beat, before the liar's own skill.
)

// catchesLie reports whether a listener sees the liar's face slip as they
// tell the lie at this event.
func (b *Town) catchesLie(listener, liar string, sequence uint64) bool {
	l := b.Entities[liar]
	closeness := 0
	switch {
	case b.isFamily(listener, liar) || b.likes(listener, liar):
		closeness = 2
	case b.recognizes(listener, liar):
		closeness = 1
	}
	return b.check("slip/"+listener+"/"+liar, sequence, b.numberOf(listener, lieHolds)+modifier(b.charmNow(l))+modifier(l.Intellect), b.eye(listener), closeness)
}

// lieTold is who lied to whom in this conversation, if anyone did.
func (b *Town) lieTold(e Event) (liar, listener string, ok bool) {
	if e.Kind != "actors_conversed" {
		return "", "", false
	}
	x := e.Payload.Dialogue
	switch {
	case x.Statement.Intent == rumorIntent:
		return e.ActorID, e.Payload.Target, true // A made-up rumor (lies.go).
	case x.Statement.Topic == lastNightTopic && x.RumorWitness != "":
		return e.Payload.Target, e.ActorID, true // The culprit's alibi (clues.go).
	}
	return "", "", false
}

// noticeSlips lets each listener to a lie this turn see the liar's face slip,
// by the rules above. It returns the events, and who the player saw slip.
func (b *Town) noticeSlips(events []Event, player string) ([]Event, []string) {
	if len(events) < 2 {
		return events, nil
	}
	var seen []string
	for _, e := range events {
		liar, listener, ok := b.lieTold(e)
		if !ok || !b.Entities[listener].aware() || !b.catchesLie(listener, liar, e.Sequence) {
			continue
		}
		memory := e.child(events[len(events)-1].Sequence+1, listener, "perception", "expression_seen", EventPayload{Target: liar, Expression: glancedAway})
		events = append(events, memory)
		b.appendSighting(listener, NotebookEntry{Tick: memory.Tick, SourceSequence: memory.Sequence, Subject: liar, Action: SightExpression, Expression: glancedAway})
		b.trustLess(listener, liar, 1)
		if listener == player {
			seen = append(seen, liar)
		}
	}
	return events, seen
}

// SlipLine is what the player sees when a liar's face slips.
func (b *Town) slipLine(liar string) string {
	return fmt.Sprintf("As %s says it, their eyes flick away from yours.", b.theName(liar))
}
