// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// A held answer comes (owner, 24 December 2026, from the talk printouts:
// "if a line eludes to follow up there needs to be"). Someone seated and
// watched who's asked "How are you holding up?" doesn't answer straight away
// (check_in.go). They answer a minute or few later, in their own time, if
// whoever asked is still there to talk to: "Sorry, miles away. Doing all
// right, thank you." If the asker has gone, it lapses; asking again is open
// to anyone. The same for everyone, whoever asked.

// HeldAnswer is an answer someone held back, to give in a moment.
type HeldAnswer struct {
	To    string // Whoever asked.
	At    int64  // The tick they'll answer from.
	Until int64  // The tick after which it lapses.
}

var heldWait = seededNumber{"held answer wait", 1, 4} // Minutes before a held answer comes.

var heldWhile = seededNumber{"held answer while", 10, 20} // Minutes it can still come in, after that.

// holdAnswer keeps an answer held, to give in a moment.
func (b *Town) holdAnswer(id, to string) {
	e := b.Entities[id]
	at := b.now + int64(b.numberOf(id, heldWait))
	e.HeldAnswer = &HeldAnswer{To: to, At: at, Until: at + int64(b.numberOf(id, heldWhile))}
	b.Entities[id] = e
}

// heldAnswerTurn is someone giving the answer they held, once their moment
// has come and the one who asked is still beside them.
func (b *Town) heldAnswerTurn(scope Scope, id string) (spatialEffect, bool) {
	e := b.Entities[id]
	h := e.HeldAnswer
	if h == nil || b.now < h.At {
		return spatialEffect{}, false
	}
	e.HeldAnswer = nil
	b.Entities[id] = e
	if b.now > h.Until || !e.aware() {
		return spatialEffect{}, false // Gone past: the moment's lost.
	}
	if !b.stillHeld(id, h.To) {
		return spatialEffect{}, false // Answered already: by someone at the table first, or picked up (dialogue.go).
	}
	seen, err := b.sightOf(scope, id)
	if err != nil || !seen.hasTarget(h.To) || !b.Entities[h.To].aware() || !inReach(e.Placement.Cell, b.Entities[h.To].Placement.Cell) { // As canTalk.
		return spatialEffect{}, false // They've gone.
	}
	x := Exchange{Question: checkInQuestion, Condition: b.conditionOf(id)}
	_, reply := b.spokenLines(x)
	answer := Exchange{Reply: reply}
	b.voiceReply(&answer, checkInQuestion, h.To, id) // everyday_voice.go
	words := b.lineAt("held-answer", "", map[string]string{"words": answer.Reply}, wordMoment{person: id, key: h.To, tick: b.now})
	said := Exchange{Words: words, Condition: x.Condition, Statement: SpeechLine{Topic: heldTopic, Intent: "personal", Tone: "plain"}}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: h.To, Dialogue: said},
		message: b.dialogueMessage(said, b.Entities[h.To].Name), entityID: id, entity: b.Entities[id]}, true
}

// stillHeld reports whether the question to id is still open: nobody has
// answered it for them, they haven't picked it up themselves, and the asker
// hasn't heard an answer since (notebook.go, recordOpenCheckIn).
func (b *Town) stillHeld(id, asker string) bool {
	notes := b.Notebooks[id]
	for i := len(notes) - 1; i >= 0; i-- {
		e := notes[i]
		if !e.Open || e.Asked || e.Overheard || e.Subject != asker {
			continue
		}
		q := e.SourceSequence
		return !b.earlyAnswerAbout(id, q) && !b.pickedUpCheckIn(id, asker, q) && !b.answeredCheckIn(asker, id, q) && !b.heardAnswer(asker, q)
	}
	return false
}

const heldTopic = "held-answer"

var heldAnswerIDs = []string{"held-answer", "words-held_lead"}

func validHeldAnswer(b *Town, id string, h *HeldAnswer) error {
	if h == nil {
		return nil
	}
	if t, ok := b.Entities[h.To]; !ok || t.Kind != Actor || h.To == id || h.At < 0 || h.Until < h.At {
		return fmt.Errorf("invalid held answer kept by %q", id)
	}
	return nil
}
