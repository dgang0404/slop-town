// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Lies, told well and spotted (docs/plans/murder-mystery.md, step 8). Only a
// lie can slip, so noticing a slip is seeing something real:
//   - Telling it well. Each time someone tells a lie (a made-up rumor, or the
//     culprit's alibi), their face may slip. How likely depends on their
//     charm and intellect together, out of twenty: at 10 between them it
//     slips half the time, at 16 a fifth, and at 20 never.
//   - Spotting it. The listener sees the slip if their perception, with two
//     more for someone they're family with or like and one more for
//     someone they know, reaches 7. A stranger's slip is hard to read.
//   - What they see is the face: the liar glances away. It is kept in the
//     notebook like any expression, and the listener trusts the liar a step
//     less for it. It isn't proof: checking with the witness still is.
//
// The same rules hold for the player, whose own lies can slip in front of a
// sharp-eyed neighbour, and who never sees their own face.
const (
	slipsVersion = 92
	slipScale    = 20 // Charm and intellect together, out of this.
	spotLevel    = 7  // Perception, with what they know of the liar, from which a slip is seen.
	glancedAway  = "glanced_away"
)

// slips reports whether a liar's face slips as they tell the lie at this event.
func (b *Bakery) slips(liar string, sequence uint64) bool {
	e := b.Entities[liar]
	skill := e.Charm + e.Intellect
	return int(seededSample(b.Seed, "slip/"+liar, sequence)%slipScale) >= skill
}

// spots reports whether a listener would see a liar's face slip.
func (b *Bakery) spots(listener, liar string) bool {
	sight := b.Entities[listener].Perception
	switch {
	case b.isFamily(listener, liar) || b.likes(listener, liar):
		sight += 2
	case b.recognizes(listener, liar):
		sight++
	}
	return sight >= spotLevel
}

// lieTold is who lied to whom in this conversation, if anyone did.
func (b *Bakery) lieTold(e Event) (liar, listener string, ok bool) {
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
func (b *Bakery) noticeSlips(events []Event, player string) ([]Event, []string) {
	if b.ContentVersion < slipsVersion || len(events) < 2 {
		return events, nil
	}
	var seen []string
	for _, e := range events {
		liar, listener, ok := b.lieTold(e)
		if !ok || !b.Entities[listener].aware() || !b.slips(liar, e.Sequence) || !b.spots(listener, liar) {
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
func (b *Bakery) slipLine(liar string) string {
	return fmt.Sprintf("As %s says it, their eyes flick away from yours.", b.theName(liar))
}
