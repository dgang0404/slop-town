// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Cutting in on the table's own talk (group-talk-feelings.md §4). Outside an
// introverted moment, a player who heard the table speak on the last turn can
// put a question over it. A seeded roll weighted by the two readinesses decides
// whether it lands. If it does, the speaker yields and the table answers. If
// not, the words are lost and the player is embarrassed. A speaker who yields
// is embarrassed if introverted and irritated if 6 or more.
const cutInIntent = "cut_in"

// Irritation lingers: on town time a step lasts six hours, most of a day; on
// the 24-turn day, six turns.
func (b *Bakery) irritatedStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 6 * 60
	}
	return 6
}

// tableSpeaker is the person at the table the actor heard speaking on the
// last turn, if any.
func (b *Bakery) tableSpeaker(actor string, members []string) string {
	if b.ContentVersion < cutInVersion || b.now <= 1 {
		return ""
	}
	notes := b.Notebooks[actor]
	for i := len(notes) - 1; i >= 0 && notes[i].Tick >= b.now-1; i-- {
		e := notes[i]
		if e.Tick == b.now-1 && e.Action == ActionSpeak && ((e.Aside && !e.Missed) || e.Joined) && e.Subject != actor && slices.Contains(members, e.Subject) {
			return e.Subject
		}
	}
	return ""
}

func (b *Bakery) cutInLines(speaker string) []DialogueChoice {
	var lines []DialogueChoice
	for _, q := range tableQuestions {
		line := q.Line
		line.Intent, line.Tone, line.To = cutInIntent, "firm", speaker
		lines = append(lines, DialogueChoice{Line: line, Words: "Cut in on the " + b.Entities[speaker].Name + ": “" + q.Words + "”"})
	}
	return lines
}

// cutInLands rolls who keeps the floor. An irritated speaker is a step harder to cut in on.
func (b *Bakery) cutInLands(actor, speaker string, circle []string) bool {
	mine, theirs := b.readinessIn(actor, circle), b.readinessIn(speaker, circle)
	if b.Entities[speaker].Irritated > 0 {
		theirs++
	}
	return int(seededSample(b.Seed, "cut-in", uint64(b.now))%uint64(mine+theirs)) < mine
}

func (b *Bakery) cutIn(view Observation, line SpeechLine, members []string) (spatialEffect, *actionFailure) {
	var question DialogueChoice
	for _, q := range tableQuestions {
		if q.Line.Topic == line.Topic {
			question = q
		}
	}
	speaker := line.To
	name := b.Entities[speaker].Name
	circle := append(slices.Clone(members), view.ObserverID)
	if !b.cutInLands(view.ObserverID, speaker, circle) {
		x := Exchange{Words: question.Words, Statement: SpeechLine{Topic: tableTopic, Intent: cutInIntent}, CutIn: speaker, Lost: true}
		return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: speaker, Dialogue: x},
			message:  "You try to cut in, “" + question.Words + "”\nThe " + name + " talks over you, and nobody hears it.",
			entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
	}
	plain := question.Line
	effect, failure := b.askWholeTable(view, plain, members)
	if failure != nil {
		return effect, failure
	}
	x := &effect.payload.Dialogue
	x.Statement.Intent, x.CutIn = cutInIntent, speaker
	effect.message = strings.Replace(effect.message, "You ask the table, ", "You cut in, ", 1)
	effect.message = strings.Replace(effect.message, "”\n", "” The "+name+" stops to let you speak.\n", 1)
	return effect, nil
}

// talksOverAtTable reports whether an irritated person at the table talks
// over the other one as they start the table's talk. Residents talk over each
// other only when irritated (owner decision, 29 November 2026).
func (b *Bakery) talksOverAtTable(interrupter, speaker string, tick int64) bool {
	if b.ContentVersion < tableTalkOverVersion || b.Entities[interrupter].Irritated == 0 {
		return false
	}
	if seededSample(b.Seed, "table-talk-over-start", uint64(tick))%talkOverStart != 0 {
		return false
	}
	circle := b.tableCircle()
	theirs, mine := b.readinessIn(interrupter, circle)+1, b.readinessIn(speaker, circle)
	return int(seededSample(b.Seed, "table-talk-over", uint64(tick))%uint64(mine+theirs)) < theirs
}

// letOffSteam eases an irritated interrupter's irritation by a step, so
// irritation passed around a table fades instead of building up.
func (b *Bakery) letOffSteam(id string) {
	e := b.Entities[id]
	if b.ContentVersion < tableTalkOverVersion || e.Irritated == 0 {
		return
	}
	if e.Irritated--; e.Irritated == 0 {
		e.IrritatedFade = 0
	} else if b.ContentVersion >= calmerTalkOverVersion {
		// What is left fades twice as soon.
		e.IrritatedFade = max(e.IrritatedFade/2, 1)
	}
	b.Entities[id] = e
}

// irritatedFrom is the readiness at which being talked over by someone irritates.
func (b *Bakery) irritatedFrom(id, by string) int {
	if b.ContentVersion >= calmerTalkOverVersion && by != "" && b.familiar(id, by) {
		return talkOverLevel
	}
	return 6
}

// talkedOver gives the person who yielded their feeling about it, and lets
// off the interrupter's steam.
func (b *Bakery) talkedOver(e Event) {
	x := e.Payload.Dialogue
	if e.Kind != "actors_conversed" {
		return
	}
	if x.TalkedOverBy != "" {
		b.letOffSteam(x.TalkedOverBy)
		return
	}
	tableTalk := x.Statement.Intent == "aside" && x.Statement.Topic == tableTopic
	if (x.Statement.Intent != cutInIntent && !tableTalk) || x.Lost || x.CutIn == "" {
		return
	}
	b.letOffSteam(e.ActorID)
	speaker := b.Entities[x.CutIn]
	if speaker.Kind != Actor {
		return
	}
	b.feelTalkedOver(x.CutIn, e.ActorID, append(b.tableCircle(), e.ActorID))
}

// feelTalkedOver gives someone who was talked over their feeling about it
// (§4): embarrassed if introverted in the moment, irritated at 6 or more, and
// nothing in between. From someone they know, it takes 8 or more to irritate.
func (b *Bakery) feelTalkedOver(id, by string, circle []string) FeltChange {
	person := b.Entities[id]
	if person.Kind != Actor {
		return ""
	}
	readiness := b.readinessIn(id, circle)
	var felt FeltChange
	switch {
	case readiness <= introvertedLevel:
		felt = feel(&person.Embarrassed, &person.EmbarrassedFade, &person.Pleased, &person.PleasedFade, b.embarrassedStepFor(person), FeltEmbarrassed, FeltMoreEmbarrassed, FeltDimmed)
	case readiness >= b.irritatedFrom(id, by):
		felt = FeltIrritated
		if person.Irritated > 0 {
			felt = FeltMoreIrritated
		}
		person.Irritated, person.IrritatedFade = min(person.Irritated+1, maxFeeling), b.irritatedStepFor(person)
	}
	b.Entities[id] = person
	return felt
}

// A person at the table who is irritated, or at readiness 8 or more, may talk
// over a question put to the whole table (§4). The readiest such person may
// start speaking at the same moment, and then a seeded roll weighted by the
// two readinesses decides who keeps the floor. If they win, the question is lost.
const (
	talkOverLevel = 8
	talkOverStart = 3 // One question in three, they start at the same moment. A placeholder to tune.
)

func (b *Bakery) talkedOverAtTable(view Observation, question DialogueChoice, members []string) (spatialEffect, bool) {
	if b.ContentVersion < talkOverVersion {
		return spatialEffect{}, false
	}
	circle := append(slices.Clone(members), view.ObserverID)
	weight := func(id string) int {
		w := b.readinessIn(id, circle)
		if b.Entities[id].Irritated > 0 {
			w++
		}
		return w
	}
	over := ""
	for _, id := range members {
		if b.Entities[id].Confidence == 0 || (b.Entities[id].Irritated == 0 && b.readinessIn(id, circle) < talkOverLevel) {
			continue
		}
		if over == "" || weight(id) > weight(over) {
			over = id
		}
	}
	if over == "" {
		return spatialEffect{}, false
	}
	// They start speaking at the same moment only some of the time.
	if seededSample(b.Seed, "talk-over-start/"+over, uint64(b.now))%talkOverStart != 0 {
		return spatialEffect{}, false
	}
	mine, theirs := max(b.readinessIn(view.ObserverID, circle), 1), weight(over)
	if int(seededSample(b.Seed, "talk-over/"+over, uint64(b.now))%uint64(mine+theirs)) >= theirs {
		return spatialEffect{}, false
	}
	x := Exchange{Words: question.Words, Statement: SpeechLine{Topic: tableTopic, Intent: askTableIntent}, Lost: true, TalkedOverBy: over}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: over, Dialogue: x},
		message:  "You ask the table, “" + question.Words + "”\nThe " + b.Entities[over].Name + " talks over you, and nobody hears your question.",
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, true
}
