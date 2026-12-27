// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Saying how you feel without being asked (docs/plans/rich-talk.md, the
// owner's test: until now you could say how you were only when asked).
// Under Tell…, anyone may tell someone they know how they truly feel now: a
// real worry, low spirits, worn out, in a temper, embarrassed, in good
// spirits, or just all right. The words are true to how they are: the menu
// offers what is so. Each is told a person once a day.
//
// The other answers by the feeling and by how they feel about the speaker:
// someone warm or fond comforts a hard feeling and is glad of a good one;
// anyone else keeps it short. A comfort is a kindness to thank them for
// later (kindness.go). Told of low spirits or being worn out, the listener
// keeps it, and may ask after them later (feel_back.go). The same for the
// player and the townsfolk.

const feelTellTopic = "feel-tell/" // And the feeling: worry, low, worn, cross, shamed, glad, fine.

// feelKinds are the feelings that can be told, in the order offered.
var feelKinds = []string{lossPocket, lossHome, "worry", "low", "worn", "cross", "shamed", "glad", "fine"}

func feelTellIDs() []string {
	var ids []string
	for _, k := range feelKinds {
		ids = append(ids, "words-feel_tell_"+k, "words-feel_tell_"+k+"_warm", "words-feel_tell_"+k+"_cool")
	}
	return ids
}

// feelsNow are the feelings someone truly has now, worth telling: the
// strongest first, and "fine" when there's nothing else to say.
func (b *Town) feelsNow(id string) []string {
	e := b.Entities[id]
	var out []string
	if kind, _ := b.robbedLately(id); kind != "" {
		out = append(out, kind) // With the brawler's pack (crime_talk.go).
	}
	if kind, _ := b.realWorry(id); kind != "" {
		out = append(out, "worry")
	}
	if b.feelsLow(e) {
		out = append(out, "low")
	}
	if b.conditionOf(id) == needsSeat {
		out = append(out, "worn")
	}
	if e.Irritated > 0 {
		out = append(out, "cross")
	}
	if e.Embarrassed > 0 {
		out = append(out, "shamed")
	}
	if b.feelsGood(e) || e.Pleased > 0 && !b.feelsLow(e) {
		out = append(out, "glad")
	}
	if len(out) == 0 {
		out = append(out, "fine")
	}
	return out
}

// feelTellChoices are the lines for telling them how you feel, one for each
// feeling not yet told them today.
func (b *Town) feelTellChoices(id, other string) []DialogueChoice {
	if !b.knowsForTalk(id, other) || b.Entities[other].Kind != Actor {
		return nil
	}
	r := b.Entities[id].Bonds[other]
	var out []DialogueChoice
	for _, kind := range b.feelsNow(id) {
		if r.FeltSaidDay == townDay(b.now) && r.FeltSaid == kind || !b.hasWordList("feel_tell_"+kind) {
			continue
		}
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: feelTellTopic + kind, Intent: "personal", Tone: "plain"}, Words: b.feelTellWords(id, other, kind)})
	}
	return out
}

func (b *Town) feelTellWords(id, other, kind string) string {
	said := b.pickWord("feel_tell_"+kind, fmt.Sprintf("%s/%s/%d", id, other, townDay(b.now)))
	if loss, vars := b.robbedLately(id); loss == kind {
		said = fillVars(said, vars)
	}
	if kind == "worry" {
		worry, subject := b.realWorry(id)
		list := b.wordList("worry_" + worry)
		if len(list) > 0 {
			what := fillVars(list[seededSample(b.Seed, "worry/"+id+"/"+subject, 0)%uint64(len(list))], map[string]string{"name": b.shortName(subject)})
			said = fillVars(said, map[string]string{"worry": what})
		}
	}
	return said
}

// feelTellLine reports whether a line tells how the speaker feels.
func feelTellLine(line SpeechLine) bool {
	return len(line.Topic) > len(feelTellTopic) && line.Topic[:len(feelTellTopic)] == feelTellTopic
}

// feelTell is telling them, and their answer: warm from someone warm or
// fond of the speaker, short from anyone else.
func (b *Town) feelTell(id, other string, c DialogueChoice) spatialEffect {
	kind := c.Line.Topic[len(feelTellTopic):]
	warm := b.fond(other, id) || b.likes(other, id) && b.Entities[other].Warm >= traitMiddle
	list := "feel_tell_" + kind + "_cool"
	if warm {
		list = "feel_tell_" + kind + "_warm"
	}
	x := Exchange{Statement: c.Line, Words: c.Words}
	if warm {
		x.Delivery = "warm" // Kept, so a comfort can be thanked for (noteFeelTell).
	}
	if b.hasWordList(list) {
		x.Reply = b.pickWord(list, fmt.Sprintf("%s/%s/%d", other, id, townDay(b.now)))
	}
	if fact, ok := b.sawLoss(other, id, kind); ok && b.hasWordList("crime_saw_who") { // crime_talk.go
		x.Reply = fillVars(b.pickWord("crime_saw_who", other+"/"+id), map[string]string{"saw": b.sightingWordsBy(fact, other, id, false)})
		x.ReplySource = fact.SourceSequence
	}
	return b.socialEffect(id, other, x)
}

// noteFeelTell keeps what was told: on the speaker, that it's been said
// today; on the listener, a low or worn feeling to ask after later; and a
// warm answer to a hard feeling is a comfort given (kindness.go).
func (b *Town) noteFeelTell(event Event) {
	x := event.Payload.Dialogue
	if !feelTellLine(x.Statement) {
		return
	}
	id, other := event.ActorID, event.Payload.Target
	if b.Entities[id].Kind != Actor || b.Entities[other].Kind != Actor {
		return
	}
	kind := x.Statement.Topic[len(feelTellTopic):]
	b.changeBond(id, other, func(r *Bond) { r.FeltSaid, r.FeltSaidDay = kind, townDay(event.Tick) })
	if kind == "low" || kind == "worn" || kind == "worry" {
		b.changeBond(other, id, func(r *Bond) { r.FeltTold, r.FeltAt = kind, event.Tick })
	}
	hard := kind != "glad" && kind != "fine"
	if hard && x.Reply != "" && x.Delivery == "warm" {
		b.kindnessDone(id, other, kindComfort, event.Tick)
	}
}
