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
func (b *Town) irritatedStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 6 * 60
	}
	return 6
}

// Keep each voice heard last turn once, most recent first.
func (b *Town) groupSpeakers(actor string, members []string) []string {
	if b.now <= 1 {
		return nil
	}
	var speakers []string
	notes := b.Notebooks[actor]
	for i := len(notes) - 1; i >= 0 && notes[i].Tick >= b.now-1; i-- {
		e := notes[i]
		if e.Tick == b.now-1 && e.Action == ActionSpeak && ((e.Aside && !e.Missed) || e.Joined) && e.Subject != actor && slices.Contains(members, e.Subject) {
			if !slices.Contains(speakers, e.Subject) {
				speakers = append(speakers, e.Subject)
			}
		}
	}
	return speakers
}

func (b *Town) cutInLines(speaker string) []DialogueChoice {
	var lines []DialogueChoice
	for _, q := range tableQuestions {
		line := q.Line
		line.Intent, line.Tone, line.To = cutInIntent, "firm", speaker
		lines = append(lines, DialogueChoice{Line: line, Words: "Cut in on " + b.theWho(b.Entities[speaker].Name) + ": “" + q.Words + "”"})
	}
	return lines
}

// cutInLands rolls who keeps the floor. An irritated speaker is a step harder to cut in on.
func (b *Town) cutInLands(actor, speaker string, circle []string) bool {
	mine, theirs := b.readinessIn(actor, circle), b.readinessIn(speaker, circle)
	if b.Entities[speaker].Irritated > 0 {
		theirs++
	}
	return b.chance("cut-in", uint64(b.now), uint64(uint64(mine+theirs)), int64(mine))
}

func (b *Town) cutIn(view Observation, line SpeechLine, members []string) (spatialEffect, *actionFailure) {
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
			message:  b.cutInLostMessage(name, question.Words),
			entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, nil
	}
	plain := question.Line
	effect, failure := b.askWholeTable(view, plain, members)
	if failure != nil {
		return effect, failure
	}
	x := &effect.payload.Dialogue
	x.Statement.Intent, x.CutIn = cutInIntent, speaker
	effect.message = strings.Replace(effect.message, "You ask the group, ", "You cut in, ", 1)
	effect.message = strings.Replace(effect.message, "”\n", "” "+b.theWhoCap(name)+" stops to let you speak.\n", 1)
	return effect, nil
}

// talksOverAtTable reports whether an irritated person at the table talks
// over the other one as they start the table's talk. Residents talk over each
// other only when irritated (owner decision, 29 November 2026).
func (b *Town) talksOverAtTable(interrupter, speaker string, tick int64) bool {
	if b.Entities[interrupter].Irritated == 0 {
		return false
	}
	if seededSample(b.Seed, "table-talk-over-start", uint64(tick))%uint64(b.number(talkOverStart)) != 0 {
		return false
	}
	circle := b.circleOf(speaker)
	theirs, mine := b.readinessIn(interrupter, circle)+1, b.readinessIn(speaker, circle)
	return b.chance("table-talk-over", uint64(tick), uint64(uint64(mine+theirs)), int64(theirs))
}

// letOffSteam eases an irritated interrupter's irritation by a step, so
// irritation passed around a table fades instead of building up.
func (b *Town) letOffSteam(id string) {
	e := b.Entities[id]
	if e.Irritated == 0 {
		return
	}
	if e.Irritated--; e.Irritated == 0 {
		e.IrritatedFade = 0
	} else {
		// What is left fades twice as soon.
		e.IrritatedFade = max(e.IrritatedFade/2, 1)
	}
	b.Entities[id] = e
}

// irritatedFrom is the readiness at which being talked over by someone irritates.
func (b *Town) irritatedFrom(id, by string) int {
	if by != "" && b.familiar(id, by) {
		return talkOverLevel
	}
	return 6
}

// talkedOver gives the person who yielded their feeling about it, and lets
// off the interrupter's steam.
func (b *Town) talkedOver(e Event) {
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
	b.feelTalkedOver(x.CutIn, e.ActorID, append(b.circleOf(e.ActorID), e.ActorID), e.Sequence)
}

// feelTalkedOver gives someone who was talked over their feeling about it
// (§4): embarrassed if introverted in the moment, irritated at 6 or more, and
// nothing in between. From someone they know, it takes 8 or more to irritate.
func (b *Town) feelTalkedOver(id, by string, circle []string, seq uint64) FeltChange {
	person := b.Entities[id]
	if person.Kind != Actor {
		return ""
	}
	readiness := b.readinessIn(id, circle)
	var felt FeltChange
	switch {
	case readiness <= introvertedLevel:
		felt = b.embarrass(&person, id, b.embarrassSteps(id, seq)) // Each in their own way (unsettling_ways.go).
	case readiness >= b.irritatedFrom(id, by):
		felt = b.irritate(&person, id, b.irritateSteps(id, seq))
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
)

// Seeded: each draws its own (seeded_number.go).
var (
	talkOverStart = seededNumber{"talk over start", 2, 4} // One question in this many, they start at the same moment.
)

func (b *Town) talkedOverAtTable(view Observation, question DialogueChoice, members []string) (spatialEffect, bool) {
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
		if b.Entities[id].Outgoing == 0 || (b.Entities[id].Irritated == 0 && b.readinessIn(id, circle) < talkOverLevel) {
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
	if seededSample(b.Seed, "talk-over-start/"+over, uint64(b.now))%uint64(b.number(talkOverStart)) != 0 {
		return spatialEffect{}, false
	}
	mine, theirs := max(b.readinessIn(view.ObserverID, circle), 1), weight(over)
	if !b.chance("talk-over/"+over, uint64(b.now), uint64(uint64(mine+theirs)), int64(theirs)) {
		return spatialEffect{}, false
	}
	x := Exchange{Words: question.Words, Statement: SpeechLine{Topic: tableTopic, Intent: askTableIntent}, Lost: true, TalkedOverBy: over}
	return spatialEffect{kind: "actors_conversed", payload: EventPayload{Target: over, Dialogue: x},
		message:  b.tableTalkedOverMessage(b.Entities[over].Name, question.Words),
		entityID: view.ObserverID, entity: b.Entities[view.ObserverID]}, true
}
