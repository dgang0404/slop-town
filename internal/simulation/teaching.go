// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type Instruction struct {
	Rule, Line string
	Depth      int
}
type Teaching struct {
	Asked   int64
	Request string
	Heard   map[string]int
	Count   map[string]int
	Last    map[string]int64
}

func (b *Town) loadLessons(pattern func(string) (string, error)) error {
	raw, err := pattern("teaching-data")
	if err != nil {
		return err
	}
	var rows map[string][]Instruction
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return err
	}
	for k, steps := range rows {
		s := b.Rules.Skills[k]
		s.Steps = steps
		b.Rules.Skills[k] = s
	}
	raw, err = pattern("teaching-voices")
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(raw), &b.Voices)
}
func (b *Town) validateLessons() error {
	for key, s := range b.Rules.Skills {
		for i, step := range s.Steps {
			if step.Rule == "" || step.Line == "" || step.Depth < 1 || step.Depth > maxStat || i > 0 && step.Depth < s.Steps[i-1].Depth {
				return fmt.Errorf("invalid instruction for %s", key)
			}
		}
	}
	return nil
}
func (b *Town) willingTeacher(pupil, teacher string) bool {
	t := b.Entities[teacher]
	if t.Trust[pupil] < 0 || slices.ContainsFunc(b.Record, func(o Offence) bool { return o.Offender == pupil }) {
		return false
	}
	if pupil == b.playerID() && teacher == b.Guide {
		return true
	}
	bar := b.likedEnoughFor(t)
	if NoTakeBacks(b.difficulty()) {
		bar = max(bar, b.rangeFor("teach/"+teacher, 1, likedLevel))
	}
	z := b.businessAt(t.Placement.Cell)
	colleagues := b.employedAt(z, teacher) && b.employedAt(z, pupil)
	return (colleagues || b.knowsForTalk(teacher, pupil)) && t.Affection[pupil]+t.Trust[pupil] >= bar
}
func (b *Town) teacherReply(pupil, teacher string) string {
	t := b.Entities[teacher]
	if teacher == b.playerID() {
		return ""
	}
	if !b.willingTeacher(pupil, teacher) {
		return "stranger"
	}
	if z, _, _, on := b.shiftHere(teacher, b.now); on {
		// A quiet spell is a chance to show a colleague. Customers come first.
		if !b.employedAt(z, pupil) || b.standing(teacher) == Unsatisfactory {
			return "busy"
		}
		for _, who := range b.peopleOn(z.FloorID) {
			if b.serving(teacher, who) {
				return "busy"
			}
		}
	}
	if t.away(b.now) || t.BusyWith != "" && t.BusyUntil >= b.now {
		return "busy"
	}
	return ""
}
func (b *Town) lessonWords(id, key string) string {
	if strings.HasPrefix(key, "job-") {
		return b.jobLine(id, strings.TrimPrefix(key, "job-"), nil)
	}
	return b.lineAt(key, key, nil, wordMoment{person: id, key: key, tick: b.now})
}
func (b *Town) teachingChoices(pupil, teacher string) []DialogueChoice {
	if pupil != b.playerID() {
		return nil
	}
	var choices []DialogueChoice
	if r := b.Entities[teacher].Teaching; r.Request != "" && r.Asked == townDay(b.now) {
		if b.skillOf(pupil, r.Request) > b.skillOf(teacher, r.Request) {
			choices = append(choices, b.lessonChoice(pupil, r.Request, "teach"))
		}
		choices = append(choices, b.lessonChoice(pupil, r.Request, "decline-lesson"))
	}
	for _, key := range slices.Sorted(maps.Keys(b.Rules.Skills)) {
		s := b.Rules.Skills[key]
		if len(s.Steps) == 0 || key == "controls" && b.difficulty() != Easy || b.skillOf(teacher, key) < 1 && teacher != b.Guide {
			continue
		}
		ask := "ask"
		if b.Entities[pupil].Teaching.Heard[key] >= len(s.Steps) {
			ask = "repeat"
		}
		choices = append(choices, b.lessonChoice(pupil, key, ask))
		if b.skillOf(pupil, key) < b.skillOf(teacher, key) && b.canShow(teacher, key) && b.canShow(pupil, key) {
			choices = append(choices, b.lessonChoice(pupil, key, "show"))
		}
	}
	return choices
}
func (b *Town) lessonChoice(pupil, key, mode string) DialogueChoice {
	return DialogueChoice{Line: SpeechLine{Intent: "personal", Topic: mode + "/" + key, Tone: "plain"}, Words: b.jobLine(pupil, mode, map[string]string{"subject": b.Rules.Skills[key].Subject})}
}
func (b *Town) explain(pupil, teacher string, c DialogueChoice) spatialEffect {
	mode, key, _ := strings.Cut(c.Line.Topic, "/")
	if mode == "show" {
		return b.demonstration(pupil, teacher, key, c)
	}
	x := Exchange{Statement: c.Line, Words: c.Words}
	reply := func(line string) spatialEffect {
		x.Reply = b.jobLine(teacher, line, nil)
		return b.socialEffect(pupil, teacher, x)
	}
	if why := b.teacherReply(pupil, teacher); why != "" {
		return reply(why)
	}
	if teacher == b.Guide && b.skillOf(teacher, key) == 0 {
		return b.refer(pupil, teacher, key)
	}
	steps := b.Rules.Skills[key].Steps
	level := b.skillOf(teacher, key)
	start := b.Entities[pupil].Teaching.Heard[key]
	if mode == "repeat" {
		start = 0
	}
	voice := "plain"
	if b.warm(teacher) {
		voice = "warm"
	} else if b.prickly(teacher) {
		voice = "prickly"
	}
	lines := []string{b.lessonWords(teacher, b.Voices[voice])}
	limit := b.rangeFor("sentences/"+teacher, 2, 3)
	for i := start; i < len(steps) && i < start+limit && steps[i].Depth <= level; i++ {
		lines = append(lines, b.lessonWords(teacher, steps[i].Line))
	}
	if len(lines) == 1 {
		b.wantsToReadUp(pupil, key) // learning_chain.go
		return reply("limit")
	}
	x.Reply = strings.Join(lines, " ")
	effect := b.socialEffect(pupil, teacher, x)
	effect.payload.Verdict = "taught"
	effect.payload.Body = key
	effect.payload.Delta = int64(start + len(lines) - 1)
	return effect
}
func (b *Town) rememberExplanation(event Event) {
	topic := event.Payload.Dialogue.Statement.Topic
	if strings.HasPrefix(topic, "teach/") || strings.HasPrefix(topic, "decline-lesson/") {
		p := b.Entities[event.Payload.Target]
		p.Teaching.Request = ""
		b.Entities[event.Payload.Target] = p
		if event.Payload.Verdict == "answered" {
			event.ActorID, event.Payload.Target = event.Payload.Target, event.ActorID
			event.Payload.Verdict = "taught"
		}
	}
	if event.Payload.Verdict == "shown-skill" {
		b.session(event, event.ActorID, event.Payload.Target, event.Payload.Body, true, 0)
		return
	}
	if event.Payload.Verdict != "taught" {
		return
	}
	key := event.Payload.Body
	id := event.ActorID
	e := b.Entities[id]
	h := maps.Clone(e.Teaching.Heard)
	if h == nil {
		h = map[string]int{}
	}
	fresh := int(event.Payload.Delta) - h[key]
	h[key] = max(h[key], int(event.Payload.Delta))
	e.Teaching.Heard = h
	b.Entities[id] = e
	b.session(event, id, event.Payload.Target, key, false, fresh)
}
