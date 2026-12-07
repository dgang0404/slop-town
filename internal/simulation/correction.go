// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// Setting the record straight (owner request, 30 November 2026). Someone who
// overhears a rumor that names them as its witness, and saw no such thing,
// can tell the person who heard it: “The porter told you I saw you sit down.
// I never saw that.” The hearer takes it as the witness's answer, the same as
// if they had asked, so the rumor is settled and its teller is trusted less.
//
// The same rules apply to everyone. Nobody can ask the player, so this is how
// a rumor naming the player gets settled. A resident named in a rumor they
// overheard sets the record straight the next time they talk with whoever
// heard it, before checking or passing on rumors of their own.
//
// The witness only knows who heard the rumor from overhearing it, and only
// corrects what they saw wrongly claimed. They don't know whether the hearer
// has already checked it; if so, the hearer says so, and nothing changes.
const (
	correctIntent     = "correct"
	correctedReply    = "Oh. Thank you for telling me."
	alreadyHeardReply = "I know. I'd heard."
)

// heardRumorsNaming are the rumors this witness overheard being told to this
// listener that name the witness, that the witness didn't see, and that they
// haven't corrected yet. Most recent first.
func (b *Town) heardRumorsNaming(witness, listener string) []NotebookEntry {
	if b.ContentVersion < correctionVersion || witness == listener {
		return nil
	}
	corrected := map[uint64]bool{}
	for _, e := range b.Notebooks[witness] {
		if e.Corrected {
			corrected[e.Checked] = true
		}
	}
	var out []NotebookEntry
	told := map[[3]string]bool{}
	for _, e := range slices.Backward(b.Notebooks[witness]) {
		if e.Witness != witness || e.Target != listener || e.Subject == listener || corrected[e.SourceSequence] {
			continue
		}
		if _, saw := b.sawSitDown(witness, e.About); saw {
			continue
		}
		key := [3]string{e.Subject, e.From, e.About}
		if told[key] {
			continue
		}
		told[key] = true
		out = append(out, e)
	}
	return out
}

// correctionWords is how the witness sets the record straight with the listener.
func (b *Town) correctionWords(rumor NotebookEntry, listener string) string {
	who := "the " + b.Entities[rumor.About].Name
	if rumor.About == listener {
		who = "you"
	}
	teller := b.Entities[rumor.Subject].Name
	if rumor.From != "" {
		source := b.Entities[rumor.From].Name
		fallback := "The " + teller + " told you the " + source + " said I saw " + who + rumoredAct + ". I never saw that."
		return b.fillPhrase("correction-full-passed", fallback,
			map[string]string{"teller": teller, "source": source, "who": who, "act": rumoredAct})
	}
	fallback := "The " + teller + " told you I saw " + who + rumoredAct + ". I never saw that."
	return b.fillPhrase("correction-full-direct", fallback,
		map[string]string{"teller": teller, "who": who, "act": rumoredAct})
}

func (b *Town) correctionLines(speaker, listener string) []DialogueChoice {
	var lines []DialogueChoice
	for _, e := range b.heardRumorsNaming(speaker, listener) {
		line := SpeechLine{Topic: e.Subject, Intent: correctIntent, Tone: "careful", Source: e.SourceSequence}
		words := b.correctionWords(e, listener)
		fallback := "Set the record straight: “" + words + "”"
		lines = append(lines, DialogueChoice{Line: line, Words: b.fillPhrase("correction-prompt", fallback, map[string]string{"words": words})})
	}
	return lines
}

// heldRumor is the listener's own memory of the rumor told at this sequence,
// if they haven't checked it yet.
func (b *Town) heldRumor(listener string, sequence uint64) (NotebookEntry, bool) {
	for _, e := range b.openRumors(listener) {
		if e.SourceSequence == sequence {
			return e, true
		}
	}
	return NotebookEntry{}, false
}

// correctionExchange is the witness telling the listener the rumor at this sequence wasn't true.
func (b *Town) correctionExchange(speaker, listener string, sequence uint64) (Exchange, bool) {
	i := slices.IndexFunc(b.heardRumorsNaming(speaker, listener), func(e NotebookEntry) bool { return e.SourceSequence == sequence })
	if i < 0 {
		return Exchange{}, false
	}
	rumor := b.heardRumorsNaming(speaker, listener)[i]
	x := Exchange{Words: b.correctionWords(rumor, listener), Reply: b.phrase("correction-reply-already", alreadyHeardReply),
		Statement: SpeechLine{Topic: rumor.Subject, Intent: correctIntent, Tone: "careful", Source: sequence}}
	if _, open := b.heldRumor(listener, sequence); open {
		x.Reply = b.phrase("correction-reply-thanks", correctedReply)
	}
	return x, true
}

func (b *Town) correctRumor(view Observation, listener string, line SpeechLine) (spatialEffect, *actionFailure) {
	x, ok := b.correctionExchange(view.ObserverID, listener, line.Source)
	if !ok {
		return spatialEffect{}, b.lineUnavailable()
	}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
}

// residentCorrection is a resident setting the record straight with the listener, if they have one to correct.
func (b *Town) residentCorrection(speaker, listener string) spatialEffect {
	rumors := b.heardRumorsNaming(speaker, listener)
	if len(rumors) == 0 {
		return spatialEffect{}
	}
	x, _ := b.correctionExchange(speaker, listener, rumors[0].SourceSequence)
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: listener, Dialogue: x},
		message: b.dialogueMessage(x, b.Entities[listener].Name), entityID: speaker, entity: b.Entities[speaker]}
}

// recordCorrection keeps the correction in both notebooks. The witness
// remembers having corrected it. The listener, if they still held the rumor,
// keeps the witness's denial as if they had asked.
func (b *Town) recordCorrection(event Event) {
	x := event.Payload.Dialogue
	speaker, listener, rumor := event.ActorID, event.Payload.Target, x.Statement.Source
	if held, open := b.heldRumor(listener, rumor); open {
		b.appendSighting(listener, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: speaker,
			Action: ActionSpeak, Checked: held.SourceSequence, Denied: true})
	}
	b.appendSighting(speaker, NotebookEntry{Tick: event.Tick, SourceSequence: event.Sequence, Subject: listener,
		Action: ActionSpeak, Checked: rumor, Denied: true, Corrected: true})
}

// correctionTrust lowers the listener's trust in whoever told them the rumor,
// if this correction settled it.
func (b *Town) correctionTrust(event Event) {
	settled, ok := b.entryAt(event.Payload.Target, event.Sequence)
	if !ok || settled.Checked == 0 {
		return
	}
	if rumor, ok := b.entryAt(event.Payload.Target, settled.Checked); ok {
		b.trustLess(event.Payload.Target, rumorTeller(rumor), b.lieCost(event.Payload.Target, rumor.From))
	}
}
