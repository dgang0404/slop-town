// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// Several ways to see each thing. The pick holds for the person and the day.
var todayLooks = map[string][]string{
	"working": {"today-working", "today-working-2", "today-working-3"},
	"reading": {"today-reading", "today-reading-2"},
	"wind":    {"today-wind", "today-wind-2"},
	"rain":    {"today-wet", "today-wet-2"},
	"cold":    {"today-cold", "today-cold-2"},
	"fog":     {"today-fog"},
	"sun":     {"today-sun"},
}

var todayIDs = []string{"today-working", "today-working-2", "today-working-3", "today-reading", "today-reading-2", "today-wind", "today-wind-2", "today-wet", "today-wet-2", "today-cold", "today-cold-2", "today-fog", "today-sun", "shift-answer", "shift-place", "shift-noon"}

// Describe an activity only while the person is actually at it.
func (b *Town) visibleTask(id string) (string, string) {
	e := b.Entities[id]
	if e.away(b.now) {
		return "", ""
	}
	at := e.Placement.Cell
	if e.BusyWith == ActionWork && e.BusyUntil >= b.now {
		words := b.Tasks[e.WorkTask]
		if t, ok := b.contractedTask(id); ok {
			words = t.Words
		}
		return words.Doing, words.Thing
	}
	if b.isStaffMember(id) && at.FloorID == b.InteriorID {
		duty := b.assignedDuty(id, b.role(id), b.now)
		words := b.Tasks[duty.Action]
		return words.Doing, words.Thing
	}
	if bz := b.businessAt(at); bz != nil && worksAt(bz, id) && b.openAt(bz, b.now) {
		if task, spot, ok := b.workSpot(bz, id); ok && spot == at && b.atTheTask(id, b.now) {
			return task.Words.Doing, task.Words.Thing
		}
	}
	return "", ""
}

// Only called on a visible person in reach and good light. No need or
// private opinion is inferred from their appearance.
func (b *Town) appearanceToday(id string) string {
	e := b.Entities[id]
	if e.Kind != Actor || e.Dead || e.Asleep {
		return ""
	}
	vars := map[string]string{"name": e.Name}
	look := func(of string) string {
		return b.fragment(todayLooks[of], wordMoment{person: id, tick: b.now, key: fmt.Sprintf("today/%s/%d", id, townDay(b.now))}, vars)
	}
	if doing, thing := b.visibleTask(id); doing != "" && thing != "" {
		vars["doing"], vars["thing"] = doing, thing
		return look("working")
	}
	if e.ReadingFrom != 0 && e.BusyWith == ActionStudy {
		return look("reading")
	}
	if mood := b.moodLookOf(id, b.now); mood != "" {
		return mood
	}
	at := e.Placement.Cell
	if b.inPlace(at, b.StreetID) || b.sideStreetOn(at.FloorID) != nil {
		switch b.weatherAt(b.now) {
		case "wind":
			return look("wind")
		case "rain":
			return look("rain")
		case "snow", "frost":
			return look("cold")
		case "fog":
			return look("fog")
		case "clear":
			if slices.Contains([]string{"morning", "around noon", "afternoon"}, b.timeOfDay(b.now)) {
				return look("sun")
			}
		}
	}
	return ""
}

func (b *Town) shiftAnswer(speaker string) string {
	m := wordMoment{person: speaker, tick: b.now}
	if _, thing := b.visibleTask(speaker); thing != "" {
		return b.lineAt("shift-answer", "", map[string]string{"thing": thing}, m)
	}
	return b.lineAt("shift-place", "", nil, m)
}
