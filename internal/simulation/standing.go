// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

type Standing int

const (
	Unsatisfactory     Standing = -1
	Satisfactory       Standing = 0
	BeyondSatisfactory Standing = 1
)

func (b *Town) standing(id string) Standing {
	e := b.Entities[id]
	score := e.Record.Repute - e.Attendance.Notices
	threshold := b.rangeFor("expectations/"+id, 3, 7)
	if score >= threshold {
		return BeyondSatisfactory
	}
	if score <= -threshold {
		return Unsatisfactory
	}
	return Satisfactory
}
func (b *Town) review(id string, e *SpatialEntity, grade int, tick int64) {
	z, _, _, on := b.shiftHere(id, tick)
	if !on || z == nil || z.FloorID != e.Placement.Cell.FloorID {
		return
	}
	b.keepHours(id, e, tick)
	limit := b.rangeFor("expectations/"+id, 3, 7) * 2
	switch grade {
	case fine:
		e.Record.Repute++
	case sound:
		if e.Record.Effort >= focusedLevel {
			e.Record.Repute++
		}
	case poor:
		e.Record.Repute--
	case mishap:
		e.Record.Repute -= b.rangeFor("serious/"+id, 1, 2)
	}
	e.Record.Repute = min(limit, max(-limit, e.Record.Repute))
}
func (b *Town) bossReview(id, other string) bool {
	z := b.businessAt(b.Entities[id].Placement.Cell)
	return z != nil && z.Worker == other && id != other && b.employedAt(z, id)
}
func (b *Town) reviewReply(id, boss string) string {
	key := "steady"
	switch b.standing(id) {
	case BeyondSatisfactory:
		key = "trusted"
	case Unsatisfactory:
		key = "warn"
	}
	return b.jobLine(boss, key, nil)
}
func (b *Town) adjustShift(id string, start, end, opens, closes int64) (int64, int64) {
	standing := b.standing(id)
	if a := b.Entities[id].Attendance; a.RosterDay == townDay(b.now) {
		standing = a.Roster
	}
	switch standing {
	case Unsatisfactory:
		return closes - (end - start), closes
	case BeyondSatisfactory:
		return opens + (closes-opens-(end-start))/2, opens + (closes-opens+(end-start))/2
	}
	return start, end
}

// Feedback changes future shifts. Moving a shift already under way can
// strand a person at work or lose the pay due at the end of the day.
func (b *Town) keepHours(id string, e *SpatialEntity, tick int64) {
	if e.Attendance.RosterDay != townDay(tick) {
		e.Attendance.Roster = b.standing(id)
		e.Attendance.RosterDay = townDay(tick)
	}
}
