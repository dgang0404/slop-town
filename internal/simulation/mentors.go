// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

func (b *Town) chooseGuide() {
	if b.Home == nil || len(b.Postings) == 0 || NoTakeBacks(b.difficulty()) {
		return
	}
	// Among familiar grown-ups, prefer someone living within an easy walk.
	best := -1
	for _, id := range b.sortedActors() {
		if id == b.playerID() || !b.isTownsfolk(id) || b.isChild(id) || b.Entities[id].Dead || !b.knewBefore(b.playerID(), id) {
			continue
		}
		h := b.homeOf(id)
		if h == nil {
			continue
		}
		distance := manhattanDistance(b.Home.Outside, h.Outside) + b.rangeFor("neighbour/"+id, 0, 4)
		if best < 0 || distance < best {
			b.Guide = id
			best = distance
		}
	}
	if b.Guide == "" {
		return
	}
	id := b.Guide
	e := b.Entities[id]
	e.Warm = max(e.Warm, b.rangeFor("patient/"+id, focusedLevel, maxStat))
	e.Careful = max(e.Careful, b.rangeFor("patient-at-work/"+id, traitMiddle, focusedLevel))
	if e.Record.Skills == nil {
		e.Record.Skills = map[string]Proficiency{}
	}
	for _, key := range []string{"making", "serving", b.Postings[0].Duty.Kind} {
		e.Record.Skills[key] = Proficiency{Skill: b.rangeFor("guide/"+key+"/"+id, 5, 7)}
	}
	e.CardsSkill = max(e.CardsSkill, b.rangeFor("regular/"+id, 3, 6))
	b.Entities[id] = e
}
func (b *Town) noteTuition(pupil, teacher, key string, tick int64) {
	for _, pair := range [][2]string{{pupil, teacher}, {teacher, pupil}} {
		id, other := pair[0], pair[1]
		e := b.Entities[id]
		r := &e.Teaching
		r.Last = maps.Clone(r.Last)
		r.Count = maps.Clone(r.Count)
		if r.Last == nil {
			r.Last = map[string]int64{}
		}
		if r.Count == nil {
			r.Count = map[string]int{}
		}
		prefix := "learnt/"
		if id == teacher {
			prefix = "taught/"
		}
		k := prefix + other + "/" + key
		if r.Last[k] != 0 && tick-r.Last[k] > b.mentorGap(id) {
			r.Count[k] = 0
		}
		r.Last[k] = tick
		r.Count[k]++
		b.Entities[id] = e
	}
}
func (b *Town) mentorGap(id string) int64 {
	return int64(b.rangeFor("mentor-gap/"+id, weekLength, weekLength*4)) * minutesPerDay
}
func (b *Town) mentors(pupil, teacher, key string, tick int64) bool {
	if teacher == "" || b.Entities[teacher].Dead {
		return false
	}
	if teacher == b.Guide && pupil == b.playerID() {
		return true
	}
	k := "learnt/" + teacher + "/" + key
	r := b.Entities[pupil].Teaching
	return r.Count[k] >= b.rangeFor("mentor/"+teacher+"/"+pupil, 2, 4) && tick-r.Last[k] <= b.mentorGap(teacher) && b.likes(teacher, pupil)
}
func (b *Town) MentorReminder() string {
	id := b.playerID()
	if b.Guide != "" && !b.Entities[b.Guide].Dead {
		return b.jobLine(b.Guide, "hello", map[string]string{"who": b.theName(b.Guide)})
	}
	for _, other := range b.sortedActors() {
		for _, key := range slices.Sorted(maps.Keys(b.Rules.Skills)) {
			if b.mentors(id, other, key, b.now) {
				return b.jobLine(id, "earned", map[string]string{"who": b.theName(other), "subject": b.Rules.Skills[key].Subject})
			}
		}
	}
	return b.jobLine(id, "no-guide", nil)
}
func (b *Town) mentorTip(id, key string, grade int) string {
	at := b.Entities[id].Placement.Cell
	for _, other := range b.peopleOn(at.FloorID) {
		t := b.Entities[other]
		if other == id || other == b.Guide || !t.aware() || t.away(b.now) || !inReach(at, t.Placement.Cell) || !b.mentors(id, other, key, b.now) {
			continue
		}
		word := "tip"
		if grade == fine {
			word = "praise"
		} else if b.now-b.Entities[id].Record.Skills[key].Last > int64(b.rangeFor("rusty/"+other, 2, 6))*minutesPerDay && b.careful(other) {
			word = "rusty"
		}
		return "\n" + b.jobLine(other, word, map[string]string{"who": capitalized(b.theName(other))})
	}
	return ""
}
func (b *Town) refer(pupil, teacher, key string) spatialEffect {
	c := b.lessonChoice(pupil, key, "ask")
	x := Exchange{Statement: c.Line, Words: c.Words, Reply: b.jobLine(teacher, "limit", nil)}
	for _, id := range b.sortedActors() {
		if id != pupil && id != teacher && b.skillOf(id, key) > 0 && !b.Entities[id].Dead && b.recognizes(teacher, id) {
			x.Reply = b.jobLine(teacher, "refer", map[string]string{"who": b.theName(id)})
			break
		}
	}
	return b.socialEffect(pupil, teacher, x)
}
