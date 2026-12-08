// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Following the thread to the thing itself (owner decision, 7 December 2026:
// more follow-ups). From followUpThingVersion, after someone tells a memory
// you can also ask about what happened, not only about the person:
//   - A favour with what was brought: “What did you need the carrot for?”
//     They give the reason they kept: stuck at work, or not up to going out.
//     A keepsake trade had no such reason: they'd been after one a while.
//   - A falling-out: “What was the falling-out about?” The cause isn't kept,
//     so the answer is in their nature: someone prickly won't go over it,
//     anyone else calls it something and nothing that still stings.
//
// The question is offered the same day, to the person who told it, and
// asking it closes it. The words are in the catalog, so a pack can change
// them. The same rules hold for anyone who asks.
const followUpThingVersion = 212

const thingIntent = "ask_thing"

var followUpThingPhraseIDs = []string{
	"follow-up-favour", "follow-up-quarrel",
	"thing-favour-work", "thing-favour-home", "thing-favour-wanted",
	"thing-quarrel-prickly", "thing-quarrel",
}

// heardMemory is the memory this asker was just told by this listener, if any.
func (b *Town) heardMemory(speaker, listener string) (KeptMemory, bool) {
	e := b.Entities[speaker]
	if b.ContentVersion < followUpThingVersion || e.HeardFrom != listener || e.HeardDay != townDay(b.now) || e.HeardAsked {
		return KeptMemory{}, false
	}
	return b.recalled(listener, e.HeardSeq, e.HeardAt)
}

// thingLine is the question about what happened, if there is one to ask.
func (b *Town) thingLine(speaker, listener string) (SpeechLine, string) {
	m, ok := b.heardMemory(speaker, listener)
	if !ok {
		return SpeechLine{}, ""
	}
	line := SpeechLine{Topic: m.Kind, Intent: thingIntent, Tone: "curious"}
	switch {
	case m.Kind == memoryHelp && m.Item != "":
		return line, b.fillPhrase("follow-up-favour", "What did you need the "+m.Item+" for?", map[string]string{"item": m.Item})
	case m.Kind == memoryQuarel:
		return line, b.phrase("follow-up-quarrel", "What was the falling-out about?")
	}
	if words := b.moreThingLine(m); words != "" {
		return line, words // follow_up_more.go
	}
	return SpeechLine{}, ""
}

// thingReply is the listener's answer about what happened.
func (b *Town) thingReply(speaker, listener string) string {
	m, ok := b.heardMemory(speaker, listener)
	if !ok {
		return b.phrase("thing-quarrel", "Something and nothing, really. It still stings.")
	}
	if words, ok := b.moreThingReply(listener, m); ok {
		return words // follow_up_more.go
	}
	if m.Kind == memoryHelp {
		switch m.Why {
		case reasonWork:
			return b.phrase("thing-favour-work", "I was stuck at work all day and couldn't get away.")
		case reasonHome:
			return b.phrase("thing-favour-home", "I wasn't up to going out, that's all.")
		}
		return b.phrase("thing-favour-wanted", "I'd been after one for a while.")
	}
	if b.prickly(listener) {
		return b.phrase("thing-quarrel-prickly", "I'd rather not go over it.")
	}
	return b.phrase("thing-quarrel", "Something and nothing, really. It still stings.")
}

// askedThing closes the question once asked.
func (b *Town) askedThing(event Event) {
	if event.Payload.Dialogue.Statement.Intent != thingIntent {
		return
	}
	e := b.Entities[event.ActorID]
	e.HeardAsked = true
	b.Entities[event.ActorID] = e
}
