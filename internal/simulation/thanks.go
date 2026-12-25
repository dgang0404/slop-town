// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Thank… (docs/plans/rich-talk.md, the acts). Until now thanks could only be
// typed as a free line, so anyone choosing from the menu couldn't say it.
// Someone who told you something today, from what they knew, can be
// thanked for it, once for each thing told: “Thanks for letting me know.”
// Being thanked pleases them and warms them to you, as being thanked for a
// hand at work does. The same rules hold for anyone who speaks.

const thankIntent = "thank"

var thanksPhraseIDs = []string{"thank-news", "thank-news-back"}

// toldToday is the last thing the listener told the speaker today, not yet
// thanked for: its place in the speaker's notebook.
func (b *Town) toldToday(speaker, listener string) (uint64, bool) {
	entries := b.Notebooks[speaker]
	today := townDay(b.now)
	thanked := b.Entities[speaker].Bonds[listener].ThankedFor
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if townDay(e.Tick) != today {
			break
		}
		if e.Subject != listener || e.Action != ActionSpeak || e.Reported == 0 || e.Overheard || e.SourceSequence <= thanked {
			continue
		}
		return e.SourceSequence, true
	}
	return 0, false
}

// thankLines is Thank…, when there's something to thank them for.
func (b *Town) thankLines(speaker, listener string) []DialogueChoice {
	seq, ok := b.toldToday(speaker, listener)
	if !ok {
		return nil
	}
	key := "thank/" + speaker + "/" + listener
	words := b.phrase("thank-news", "Thanks for letting me know.")
	if b.hasWordList("thank_news") {
		words = b.fillSlots("{~thank_news}", key)
	}
	return []DialogueChoice{{Line: SpeechLine{Topic: "news", Intent: thankIntent, Tone: "warm", Source: seq}, Words: words}}
}

// thankReply is the one thanked, answering.
func (b *Town) thankReply(listener string) string {
	if b.hasWordList("free_thanks_back") {
		return b.fillSlots("{~free_thanks_back}", "thanked/"+listener)
	}
	return b.phrase("thank-news-back", "You're welcome.")
}

// noteThanks: the thing told is thanked for, and the one told pleased.
func (b *Town) noteThanks(event Event) {
	x := event.Payload.Dialogue
	if x.Statement.Intent != thankIntent {
		return
	}
	speaker, listener := event.ActorID, event.Payload.Target
	b.changeBond(speaker, listener, func(r *Bond) { r.ThankedFor = max(r.ThankedFor, x.Statement.Source) })
	person := b.Entities[listener]
	if person.Kind != Actor {
		return
	}
	feel(&person.Pleased, &person.PleasedFade, &person.Embarrassed, &person.EmbarrassedFade, b.pleasedStepFor(listener), FeltPleased, FeltMorePleased, FeltEased)
	b.Entities[listener] = person
	b.warmTo(listener, speaker)
}
