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

const (
	feelBackAfter = 60 // Minutes before it's worth asking after someone again.
	feelKind      = "feel"
	feelReply     = "feel-back-reply/" // The player's answer when asked after: better or still.
)

// FeelBetterLine is the player's answer, better, when someone asks after
// them, offered first.
var FeelBetterLine = SpeechLine{Topic: feelReply + "better", Intent: "personal", Tone: "plain"}

var feelBackIDs = []string{"words-feel_back_shaken", "words-feel_back_worn", "words-feel_back_better", "words-feel_back_still", "words-feel_back_glad", "words-feel_back_offer", "feel-back-earlier", "feel-back-yesterday"}

// feelBackTold is the last time someone told this person they were low or
// worn out, today or yesterday, at least an hour ago and not yet asked after.
func (b *Town) feelBackTold(id, other string) (NotebookEntry, bool) {
	told, ok := b.feelBackNoted(id, other)
	if said, saidOk := b.feelBackSaid(id, other); saidOk && (!ok || said.Tick > told.Tick) {
		return said, true // Told unasked (feelings_told.go).
	}
	return told, ok
}

// feelBackSaid is a hard feeling the other told this one unasked, today or
// yesterday, at least an hour ago and not yet asked after.
func (b *Town) feelBackSaid(id, other string) (NotebookEntry, bool) {
	r := b.Entities[id].Bonds[other]
	if r.FeltTold == "" || townDay(r.FeltAt) < townDay(b.now)-1 || b.now-r.FeltAt < feelBackAfter {
		return NotebookEntry{}, false
	}
	if at, asked := b.Entities[id].AskedAfter[other]; asked && at >= r.FeltAt {
		return NotebookEntry{}, false
	}
	cond := shaken
	if r.FeltTold == "worn" {
		cond = needsSeat
	}
	return NotebookEntry{Tick: r.FeltAt, Subject: other, Action: ActionSpeak, Condition: cond}, true
}

// feelBackNoted is the same, from what was said when asked.
func (b *Town) feelBackNoted(id, other string) (NotebookEntry, bool) {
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
	if other == b.playerID() { // The player answers in their own words.
		p := b.Entities[other]
		p.Thread = &TalkThread{With: id, Kind: feelKind, Step: feelKind, Key: key, At: b.now}
		b.Entities[other] = p
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: b.feelBackWords(id, other, told)})
		effect.entity = e
		return effect
	}
	x := Exchange{Statement: c.Line, Words: b.feelBackWords(id, other, told), Reply: b.pickWord(reply, key), ThreadOn: b.pickWord(close, key)}
	effect := b.socialEffect(id, other, x)
	effect.entity = e
	return effect
}

// feelAnswers are the player's answers when someone has asked after them.
func (b *Town) feelAnswers(id, other string) []DialogueChoice {
	t := b.Entities[id].Thread
	if t == nil || t.Step != feelKind || t.With != other || b.now-t.At > threadFresh {
		return nil
	}
	return []DialogueChoice{
		{Line: FeelBetterLine, Words: b.pickWord("feel_back_better", t.Key)},
		{Line: SpeechLine{Topic: feelReply + "still", Intent: "personal", Tone: "plain"}, Words: b.pickWord("feel_back_still", t.Key)},
	}
}

// feelAnswer is the player's answer; the one who asked closes it.
func (b *Town) feelAnswer(id, other string, c DialogueChoice) spatialEffect {
	e := b.Entities[id]
	t := e.Thread
	if t == nil || t.Step != feelKind || t.With != other {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	how, _ := strings.CutPrefix(c.Line.Topic, feelReply)
	close := "feel_back_offer"
	if how == "better" {
		close = "feel_back_glad"
	}
	e.Thread = nil
	b.Entities[id] = e
	effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: b.pickWord("feel_back_"+how, t.Key), Reply: b.pickWord(close, t.Key)})
	effect.entity = e
	return effect
}

// feelAnswerLine reports whether a talk line answers being asked after.
func feelAnswerLine(line SpeechLine) bool { return strings.HasPrefix(line.Topic, feelReply) }
