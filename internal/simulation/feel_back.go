// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Asking after someone (docs/plans/follow-ups.md, part 4: follow-ups about
// what was said, not only what was done). Someone who heard another say they
// were having a hard time, or worn out, may ask after them later, the same
// day or the next: "You seemed to be having a hard time earlier. Any
// better?" The answer is true to how they feel now, and the one who asked
// has a word to close it. Once for each time they were told.

const feelBackAfter = 60 // Minutes before it's worth asking after someone again.

var feelBackIDs = []string{"words-feel_back_shaken", "words-feel_back_worn", "words-feel_back_better", "words-feel_back_still", "words-feel_back_glad", "words-feel_back_offer", "feel-back-earlier", "feel-back-yesterday"}

// feelBackTold is the last time someone told this person they were low or
// worn out, today or yesterday, at least an hour ago and not yet asked after.
func (b *Town) feelBackTold(id, other string) (NotebookEntry, bool) {
	entries := b.Notebooks[id]
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if townDay(e.Tick) < townDay(b.now)-1 {
			break
		}
		if e.Subject != other || e.Overheard || (e.Condition != shaken && e.Condition != needsSeat) {
			continue
		}
		if at, asked := b.Entities[id].AskedAfter[other]; b.now-e.Tick < feelBackAfter || asked && at >= e.Tick {
			return NotebookEntry{}, false
		}
		return e, true
	}
	return NotebookEntry{}, false
}

// feelBackChoice is the talk choice to ask after them, if there's one.
func (b *Town) feelBackChoice(id, other string) (DialogueChoice, bool) {
	told, ok := b.feelBackTold(id, other)
	if !ok || !b.knowsForTalk(id, other) {
		return DialogueChoice{}, false
	}
	return DialogueChoice{Line: SpeechLine{Topic: "feel-back", Intent: "personal", Tone: "gentle"}, Words: b.feelBackWords(id, other, told)}, true
}

func (b *Town) feelBackWords(id, other string, told NotebookEntry) string {
	when := b.phrase("feel-back-earlier", "earlier")
	if townDay(told.Tick) < townDay(b.now) {
		when = b.phrase("feel-back-yesterday", "yesterday")
	}
	list := "feel_back_shaken"
	if told.Condition == needsSeat {
		list = "feel_back_worn"
	}
	return strings.ReplaceAll(b.pickWord(list, fmt.Sprintf("feel/%s/%s/%d", id, other, told.Tick)), "{when}", when)
}

// pickWord is one word of a list, seeded on key, its own slots filled.
func (b *Town) pickWord(list, key string) string {
	words := b.wordList(list)
	return b.fillSlots(words[seededSample(b.Seed, "pick/"+list+"/"+key, 0)%uint64(len(words))], key)
}

// feelBack is asking after them: they answer as they are now, and the one
// who asked closes it.
func (b *Town) feelBack(id, other string, c DialogueChoice) spatialEffect {
	told, ok := b.feelBackTold(id, other)
	if !ok {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	key := fmt.Sprintf("feel/%s/%s/%d", id, other, told.Tick)
	reply, close := "feel_back_still", "feel_back_offer"
	if o := b.Entities[other]; b.conditionOf(other) == doingFine || b.feelsGood(o) {
		reply, close = "feel_back_better", "feel_back_glad"
	}
	e := b.Entities[id]
	e.AskedAfter = setDay(e.AskedAfter, other, told.Tick)
	b.Entities[id] = e
	x := Exchange{Statement: c.Line, Words: b.feelBackWords(id, other, told), Reply: b.pickWord(reply, key), ThreadOn: b.pickWord(close, key)}
	effect := b.socialEffect(id, other, x)
	effect.entity = e
	return effect
}
