// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var todayIDs = []string{"today-working", "today-wind", "today-wet", "today-cold", "today-reading", "shift-answer", "shift-place", "shift-noon"}

// Describe an activity only while the person is actually at it.
func (b *Town) visibleTask(id string) (string, string) {
	e := b.Entities[id]
	at := e.Placement.Cell
	if e.BusyWith == ActionWork && e.BusyUntil >= b.now {
		words := b.Tasks[e.WorkTask]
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
	m := wordMoment{person: id, tick: b.now}
	vars := map[string]string{"name": e.Name}
	if doing, thing := b.visibleTask(id); doing != "" && thing != "" {
		vars["doing"], vars["thing"] = doing, thing
		return b.lineAt("today-working", "", vars, m)
	}
	if e.ReadingFrom != 0 && e.BusyWith == ActionStudy {
		return b.lineAt("today-reading", "", vars, m)
	}
	if look := b.moodLookOf(id, b.now); look != "" {
		return look
	}
	at := e.Placement.Cell
	if b.inPlace(at, b.StreetID) || b.sideStreetOn(at.FloorID) != nil {
		switch b.weatherAt(b.now) {
		case "wind":
			return b.lineAt("today-wind", "", vars, m)
		case "rain":
			return b.lineAt("today-wet", "", vars, m)
		case "snow", "frost":
			return b.lineAt("today-cold", "", vars, m)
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
