// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// A request addressed to the player leaves the explanation up to them.
// A pupil only asks at a real station or table, once in a day.
func (b *Town) pupilTurn(id string, tick int64, planned spatialEffect) spatialEffect {
	if planned.kind != "" || !b.smallTalkFree(id, tick) || b.famished(id) {
		return planned
	}
	e := b.Entities[id]
	if e.Teaching.Asked == townDay(tick) || tick%int64(b.rangeFor("ask-interval/"+id, 7, 23)) != 0 {
		return planned
	}
	z := b.businessAt(e.Placement.Cell)
	if z == nil {
		return planned
	}
	subject := ""
	if b.employedAt(z, id) {
		if j := b.contractOn(id, townDay(tick)); j != nil {
			subject = j.Duty.Kind
		} else if t, ok := b.roleTask(z, id); ok {
			subject = t.Duty.Kind
		} else if h := b.handOf(id); h != nil {
			for _, j := range b.Postings {
				if j.Floor == z.FloorID && j.Role == h.Role {
					subject = j.Duty.Kind
					break
				}
			}
		}
	}
	if subject == "" {
		if _, _, ok := b.gameTable(id); ok {
			subject = "euchre"
		}
	}
	if subject == "" || len(b.Rules.Skills[subject].Steps) == 0 {
		return planned
	}
	for _, teacher := range b.peopleOn(z.FloorID) {
		t := b.Entities[teacher]
		if teacher == id || !t.aware() || t.away(tick) || !inReach(e.Placement.Cell, t.Placement.Cell) || b.skillOf(teacher, subject) <= b.skillOf(id, subject) || !b.recognizes(id, teacher) && !b.employedAt(z, teacher) {
			continue
		}
		mode := "ask"
		if b.canShow(id, subject) && b.canShow(teacher, subject) && e.Teaching.Heard[subject] > 0 {
			mode = "show"
		}
		c := b.lessonChoice(id, subject, mode)
		if teacher == b.playerID() {
			c.Line.Topic = "request/" + subject
			x := b.socialEffect(id, teacher, Exchange{Statement: c.Line, Words: c.Words})
			x.entity.Teaching.Asked = townDay(tick)
			x.entity.Teaching.Request = subject
			return x
		}
		if b.teacherReply(id, teacher) != "" {
			continue
		}
		x := b.explain(id, teacher, c)
		if x.payload.Verdict == "" {
			continue
		}
		x.entity.Teaching.Asked = townDay(tick)
		return x
	}
	return planned
}
func (b *Town) answerPupil(id, pupil string, c DialogueChoice) spatialEffect {
	mode, key, _ := strings.Cut(c.Line.Topic, "/")
	x := Exchange{Statement: c.Line, Words: c.Words, Reply: b.jobLine(pupil, "later", nil)}
	if mode == "decline-lesson" {
		return b.socialEffect(id, pupil, x)
	}
	// Swap speaker and listener for the explanation, preserving who learns.
	request := b.lessonChoice(pupil, key, "ask")
	instruction := b.explain(pupil, id, request)
	x.Words = instruction.payload.Dialogue.Reply
	if instruction.payload.Verdict == "taught" {
		x.Reply = b.jobLine(pupil, "thanks", nil)
	}
	effect := b.socialEffect(id, pupil, x)
	if instruction.payload.Verdict == "taught" {
		effect.payload.Body = key
		effect.payload.Verdict = "answered"
		effect.payload.Delta = instruction.payload.Delta
	}
	return effect
}
