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

// talkedOver gives the person who yielded to a cut-in their feeling about it.
func (b *Bakery) talkedOver(e Event) {
	x := e.Payload.Dialogue
	if e.Kind != "actors_conversed" || x.Statement.Intent != cutInIntent || x.Lost || x.CutIn == "" {
		return
	}
	speaker := b.Entities[x.CutIn]
	if speaker.Kind != Actor {
		return
	}
	readiness := b.readinessIn(x.CutIn, append(b.tableCircle(), e.ActorID))
	switch {
	case readiness <= introvertedLevel:
		feel(&speaker.Embarrassed, &speaker.EmbarrassedFade, &speaker.Pleased, &speaker.PleasedFade, b.embarrassedStep(), FeltEmbarrassed, FeltMoreEmbarrassed, FeltDimmed)
	case readiness >= 6:
		speaker.Irritated, speaker.IrritatedFade = min(speaker.Irritated+1, maxFeeling), b.irritatedStep()
	}
	b.Entities[x.CutIn] = speaker
}
