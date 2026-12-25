// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Confronting someone about a lie (docs/plans/depth.md, step 2). In a sized
// town, someone who has found out that what a person told them
// wasn't true can tell them so: “Bramble Oakhollow doesn't remember seeing
// you at home last evening.” It is offered once for each lie found out, for
// anything the person told them firsthand: a made-up rumor, or a mystery
// culprit's alibi. It's the same rule for everyone: a townsperson who found
// out a lie confronts the teller the next time they talk, after any rumor
// checks and corrections.
//
// What the person confronted does depends on who they are and what they did:
//   - A culprit, about their alibi, confesses if they are nervous by nature
//     and the confronter has more on them: they saw the culprit's face slip,
//     or saw them out and about on the evening of the crime. Otherwise a
//     careful culprit goes quiet, and anyone else insists.
//   - Someone who made up a rumor owns up if they're warm or nervous by
//     nature, and otherwise insists the witness has forgotten.
//
// Owning up wins back a step of trust; insisting on a lie costs one more. A
// confession names no place or weapon: the case is still to be put together.
const (
	confrontIntent = "confront"

	confessed = "confessed"
	silent    = "silent"
	insisted  = "insisted"
	admitted  = "admitted"

	// Pressed on it once more, the same day, after insisting: they come
	// round, or hold to it.
	pressedGave = "pressed-gave"
	pressedHeld = "pressed-held"
	pressTone   = "press"
)

// confrontReplies are what each response says.
var confrontReplies = map[string]string{
	confessed: "… All right. It was me. I never meant it to go so far.",
	silent:    "I've nothing more to say to you.",
	insisted:  "Then they've forgotten. I know what I was told.",
	admitted:  "You're right. I made it up. I'm sorry.",

	pressedGave: "Maybe I heard it wrong. I'm sorry.",
	pressedHeld: "Believe what you like.",
}

// confrontReplyText is what the response says: insisting on an alibi is about where they were.
func (b *Town) confrontReplyText(response string, alibi bool) string {
	if response == insisted && alibi {
		return b.phrase(confrontReplyID(response, alibi), "Then they've forgotten. I know where I was.")
	}
	return b.phrase(confrontReplyID(response, alibi), confrontReplies[response])
}

// confrontReplyID is the catalog line a response is said by.
func confrontReplyID(response string, alibi bool) string {
	if response == insisted && alibi {
		return "confront-reply-insisted-alibi"
	}
	return map[string]string{
		confessed: "confront-reply-confessed", silent: "confront-reply-silent",
		insisted: "confront-reply-insisted", admitted: "confront-reply-admitted",
		pressedGave: "confront-reply-pressed-gave", pressedHeld: "confront-reply-pressed-held",
	}[response]
}

// foundLie is a claim someone told the owner firsthand, and the check that
// found it untrue.
type foundLie struct{ claim, check NotebookEntry }

// liesToConfront are the lies the speaker found out that the listener told
// them firsthand and that the speaker hasn't confronted them with. Oldest first.
func (b *Town) liesToConfront(speaker, listener string) []foundLie {
	if speaker == listener {
		return nil
	}
	notes := b.Notebooks[speaker]
	confronted := map[uint64]bool{}
	for _, n := range notes {
		if n.Confronted != 0 {
			confronted[n.Confronted] = true
		}
	}
	var out []foundLie
	for _, n := range notes {
		if n.Checked == 0 || !n.Denied || n.Corrected {
			continue
		}
		claim, ok := b.entryAt(speaker, n.Checked)
		if !ok || claim.Subject != listener || claim.From != "" || claim.Witness == "" || confronted[claim.SourceSequence] {
			continue
		}
		confronted[claim.SourceSequence] = true // One confrontation per lie, however many checks.
		out = append(out, foundLie{claim, n})
	}
	return out
}

// confrontWords is what the speaker says.
func (b *Town) confrontWords(lie foundLie, listener string) string {
	who := "you"
	if lie.claim.About != listener {
		who = b.theName(lie.claim.About)
	}
	witness := capitalize(b.theName(lie.claim.Witness))
	act := b.claimedAct(lie.claim)
	fallback := witness + " doesn't remember seeing " + who + act + "."
	return capitalize(b.fillPhrase("confront-prompt", fallback, map[string]string{
		"witness": witness, "who": who, "act": act,
	}))
}

// confrontResponse is what the listener does when confronted with this lie.
func (b *Town) confrontResponse(lie foundLie, speaker, listener string) string {
	nervous := b.Entities[listener].Nerves >= focusedLevel
	if lie.claim.Alibi {
		switch {
		case nervous && b.hasMoreOn(speaker, listener):
			return confessed
		case b.careful(listener):
			return silent
		}
		return insisted
	}
	if b.warm(listener) || nervous {
		return admitted
	}
	return insisted
}

// hasMoreOn is whether the speaker has seen something else against the
// listener: their face slip as they spoke, or them out on the crime's evening.
func (b *Town) hasMoreOn(speaker, listener string) bool {
	m := b.Mystery
	return slices.ContainsFunc(b.Notebooks[speaker], func(n NotebookEntry) bool {
		if n.Subject != listener {
			return false
		}
		slipped := n.Action == SightExpression && n.Expression == glancedAway
		outThatEvening := m != nil && eveningAction(n.Action) && n.Tick >= m.Evening && townDay(n.Tick) == townDay(m.Evening)
		return slipped || outThatEvening
	})
}

func (b *Town) confrontLines(speaker, listener string) []DialogueChoice {
	var lines []DialogueChoice
	for _, lie := range b.liesToConfront(speaker, listener) {
		line := SpeechLine{Topic: lie.claim.Witness, Intent: confrontIntent, Tone: "firm", Source: lie.claim.SourceSequence}
		lines = append(lines, DialogueChoice{Line: line, Words: b.confrontWords(lie, listener)})
	}
	for _, claim := range b.pressable(speaker, listener) {
		line := SpeechLine{Topic: claim.Witness, Intent: confrontIntent, Tone: pressTone, Source: claim.SourceSequence}
		lines = append(lines, DialogueChoice{Line: line, Words: b.pressWords(claim, speaker)})
	}
	return lines
}

// pressable are the lies the speaker confronted the listener with today
// and heard insisted on, not yet pressed: a dispute goes on past "Then
// they've forgotten" (owner, 25 December 2026, reading round 3's
// disagreement). Once a lie, the same for everyone.
func (b *Town) pressable(speaker, listener string) []NotebookEntry {
	pressed := map[uint64]bool{}
	for _, n := range b.Notebooks[speaker] {
		if n.Confronted != 0 && (n.Response == pressedGave || n.Response == pressedHeld) {
			pressed[n.Confronted] = true
		}
	}
	var out []NotebookEntry
	for _, n := range b.Notebooks[speaker] {
		if n.Confronted == 0 || n.Subject != listener || n.Response != insisted || pressed[n.Confronted] || townDay(n.Tick) != townDay(b.now) {
			continue
		}
		if claim, ok := b.entryAt(speaker, n.Confronted); ok && !claim.Alibi {
			pressed[n.Confronted] = true
			out = append(out, claim)
		}
	}
	return out
}

// pressWords stand up for whoever the lie was about.
func (b *Town) pressWords(claim NotebookEntry, speaker string) string {
	if claim.About == speaker {
		return b.phrase("confront-press-me", "I'd never do that, and you know it.")
	}
	who := b.theName(claim.About)
	return capitalize(b.fillPhrase("confront-press", who+" would never do that, and you know it.", map[string]string{"who": who}))
}

// pressResponse: someone fond of the speaker comes round; anyone else holds
// to it, now and then giving way all the same.
func (b *Town) pressResponse(speaker, listener string) string {
	if b.Entities[listener].Affection[speaker] >= likedLevel || b.chance("confront/press/"+listener+"/"+speaker, uint64(max(b.now, 1)), 3, 1) {
		return pressedGave
	}
	return pressedHeld
}

// confrontExchange is the speaker confronting the listener with the lie told at this sequence.
func (b *Town) confrontExchange(speaker, listener string, sequence uint64, press bool) (Exchange, bool) {
	if press {
		for _, claim := range b.pressable(speaker, listener) {
			if claim.SourceSequence == sequence {
				response := b.pressResponse(speaker, listener)
				return Exchange{Words: b.pressWords(claim, speaker), Reply: b.confrontReplyText(response, false), Response: response,
					Statement: SpeechLine{Topic: claim.Witness, Intent: confrontIntent, Tone: pressTone, Source: sequence}}, true
			}
		}
		return Exchange{}, false
	}
	lies := b.liesToConfront(speaker, listener)
	i := slices.IndexFunc(lies, func(l foundLie) bool { return l.claim.SourceSequence == sequence })
	if i < 0 {
		return Exchange{}, false
	}
	response := b.confrontResponse(lies[i], speaker, listener)
	return Exchange{Words: b.confrontWords(lies[i], listener), Reply: b.confrontReplyText(response, lies[i].claim.Alibi), Response: response,
		Statement: SpeechLine{Topic: lies[i].claim.Witness, Intent: confrontIntent, Tone: "firm", Source: sequence}}, true
}

func (b *Town) confront(view Observation, listener string, line SpeechLine) (spatialEffect, *actionFailure) {
	x, ok := b.confrontExchange(view.ObserverID, listener, line.Source, line.Tone == pressTone)
	if !ok {
		return spatialEffect{}, b.lineUnavailable()
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

// residentConfront is a resident confronting the listener with a lie they found out, if they have one.
func (b *Town) residentConfront(speaker, listener string) spatialEffect {
	lies := b.liesToConfront(speaker, listener)
	if len(lies) == 0 {
		if pressed := b.pressable(speaker, listener); len(pressed) > 0 {
			x, _ := b.confrontExchange(speaker, listener, pressed[0].SourceSequence, true)
			return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
				message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
		}
		return spatialEffect{}
	}
	x, _ := b.confrontExchange(speaker, listener, lies[0].claim.SourceSequence, false)
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
}

// recordConfront keeps the confrontation in both notebooks: the speaker
// remembers what the listener did, and the listener being confronted.
func (b *Town) recordConfront(event Event) {
	x := event.Payload.Dialogue
	speaker, listener := event.ActorID, event.Payload.Target
	b.appendSighting(speaker, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: listener,
		Action: ActionSpeak, Confronted: x.Statement.Source, Response: x.Response})
	b.appendSighting(listener, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: speaker,
		Action: ActionSpeak, ConfrontedBy: true, Response: x.Response})
}

// confrontTrust: owning up wins back a step of trust, and insisting on a lie costs one more.
func (b *Town) confrontTrust(event Event) {
	switch event.Payload.Dialogue.Response {
	case admitted, pressedGave:
		b.trustMore(event.ActorID, event.Payload.Target)
	case insisted:
		b.trustLess(event.ActorID, event.Payload.Target, 1)
	}
}

func (b *Town) validConfrontNote(owner string, e NotebookEntry) error {
	if e.Confronted == 0 && !e.ConfrontedBy && e.Response == "" {
		return nil
	}
	_, known := confrontReplies[e.Response]
	bad := e.Action != ActionSpeak || !known || (e.Confronted != 0) == e.ConfrontedBy ||
		e.Witness != "" || e.Checked != 0 || e.Reported != 0
	if !bad && e.Confronted != 0 {
		claim, ok := b.entryAt(owner, e.Confronted)
		bad = !ok || claim.Subject != e.Subject || claim.Witness == "" || e.Confronted >= e.SourceSequence
	}
	if bad {
		return fmt.Errorf("invalid confrontation for %q at sequence %d", owner, e.SourceSequence)
	}
	return nil
}
