// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// Demonstrations require both people at the place the lesson describes.
func (b *Town) canShow(id, key string) bool {
	at := b.Entities[id].Placement.Cell
	switch key {
	case "football":
		_, ok := b.footballPitch(at)
		return ok
	case "cricket":
		return b.onField(id)
	case "bridge", "euchre", "poker":
		_, _, ok := b.gameTable(id)
		return ok
	}
	if SportName(key) {
		return b.sportPlace(id, key)
	}
	if at.FloorID == b.InteriorID {
		for _, d := range b.workplaceTasks() {
			if d.Kind == key && b.equipmentInReach(d.Equipment, at) {
				return true
			}
		}
	} else if z := b.businessAt(at); z != nil {
		for _, t := range b.PlaceWork[z.Kind] {
			if t.Duty.Kind == key {
				if spot, ok := b.taskSpot(z, t); ok && inReach(at, spot) {
					return true
				}
			}
		}
	}
	return false
}
func (b *Town) demonstration(pupil, teacher, key string, c DialogueChoice) spatialEffect {
	x := Exchange{Statement: c.Line, Words: c.Words}
	why := b.teacherReply(pupil, teacher)
	if why == "" && (!b.canShow(pupil, key) || !b.canShow(teacher, key) || b.skillOf(pupil, key) >= b.skillOf(teacher, key)) {
		why = "limit"
	}
	if why != "" {
		x.Reply = b.jobLine(teacher, why, nil)
		return b.socialEffect(pupil, teacher, x)
	}
	x.Reply = b.jobLine(teacher, "watch", nil) + " " + b.lessonWords(teacher, b.Rules.Skills[key].Steps[0].Line)
	effect := b.socialEffect(pupil, teacher, x)
	effect.payload.Verdict = "shown-skill"
	effect.payload.Body = key
	return effect
}
func (b *Town) session(event Event, pupil, teacher, key string, shown bool, fresh int) {
	b.noteTuition(pupil, teacher, key, event.Tick)
	t := b.Entities[teacher]
	level := b.skillOf(teacher, key)
	if shown {
		b.practiseSkill(pupil, key, event.Tick, level, true)
	}
	if b.warm(teacher) || t.Warm >= b.rangeFor("kind-explanation/"+teacher, 1, traitMiddle) {
		b.practiseAbility(&t.Charm, &t.CharmPractice, &t.CharmTick, maxStat, event.Tick)
	}
	if fresh > 0 || shown {
		b.practiseAbility(&t.Intellect, &t.IntellectPractice, &t.IntellectTick, maxStat, event.Tick)
	}
	b.Entities[teacher] = t
	if key == "controls" {
		return
	}
	for _, id := range b.peopleOn(t.Placement.Cell.FloorID) {
		if id == pupil || id == teacher || !b.Entities[id].aware() || !b.withinEarshot(id, t.Placement.Cell, smallTalkReach) || b.skillOf(id, key) >= level {
			continue
		}
		if b.chance("listen/lesson/"+id, uint64(event.Tick), maxStat, int64(b.Entities[id].Curious)) {
			b.practiseSkill(id, key, event.Tick, level, false)
		}
	}
}
func lessonTopic(topic string) bool {
	mode, _, ok := strings.Cut(topic, "/")
	return ok && slices.Contains([]string{"ask", "repeat", "show"}, mode)
}
