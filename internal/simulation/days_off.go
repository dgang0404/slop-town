// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Days off (the owner's request, 12 December 2026). Everyone in a sized
// town has one or two free days in each seven, picked for them by the seed,
// so not everyone has the same days. On a free day:
//   - a worker doesn't go to work, and plans the day like anyone else
//     (needs.go), as long as someone else at their place is working that
//     day; a place's only worker keeps working until the town has a week
//     with a quiet Sunday;
//   - anyone, worker or not, goes out a second time, in the afternoon,
//     once they're back from the day's first outing: a day out in town;
//   - and their visits last a seeded hour to two and a half, not the
//     errand's ten to thirty minutes.
//
// Townsfolk spent about nine waking minutes in ten at home, on one outing a
// day, so they rarely met; a free day gives them more time among people.
const (
	weekLength                     = 7
	dayOutVisitMin, dayOutVisitMax = 60, 150      // Minutes a visit lasts on a free day, against 10 to 30 on others.
	secondOutFrom, secondOutSpread = 13 * 60, 210 // Minutes: the afternoon outing sets off between 13:00 and 16:30.
)

// dayOff reports whether this is one of this person's free days.
func (b *Town) dayOff(id string, day int64) bool {
	if b.Entities[id].Contract == nil && !b.isTownsfolk(id) && !b.isStaffMember(id) || day < 1 {
		return false // Townsfolk, and the workplace's staff (step 3, part 3).
	}
	slot := (day - 1) % weekLength
	first := int64(seededSample(b.Seed, "dayoff/"+id, 0) % weekLength)
	if slot == first {
		return true
	}
	if seededSample(b.Seed, "dayoff/two/"+id, 0)%2 == 0 {
		return false // One free day a week.
	}
	return slot == (first+3+int64(seededSample(b.Seed, "dayoff/second/"+id, 0)%2))%weekLength // A second, a few days on.
}

// offWork reports whether this worker has the day off: a free day, and
// someone else at their place is working that day, so a place is never left
// with nobody: the police station always has a constable on.
func (b *Town) offWork(id string, day int64) bool {
	if b.Entities[id].Contract != nil {
		return b.dayOff(id, day)
	}
	if !b.dayOff(id, day) {
		return false
	}
	var staff []string
	if bz := b.workplaceOf(id); bz != nil {
		staff = append([]string{bz.Worker}, bz.Helpers...)
	} else if b.handOf(id) != nil {
		for _, h := range b.hands {
			staff = append(staff, h.ID)
		}
	} else if b.isStaffMember(id) {
		for _, post := range b.staffPosts() { // The workplace's staff.
			staff = append(staff, url.PathEscape(b.WorldID)+"/"+post.LocalID())
		}
	}
	for _, other := range staff {
		if other != id && other != "" && !b.dayOff(other, day) {
			return true
		}
	}
	return false
}

// secondOuting starts a free day's afternoon outing: once, after the first,
// from home, at the seeded minute. It clears the day's outing so a new one
// is chosen (outings.go).
func (b *Town) secondOuting(id string, e SpatialEntity, tick int64) (SpatialEntity, bool) {
	day, minute := townDay(tick), b.ClockMinute(tick)
	if !b.dayOff(id, day) || e.SecondOutDay == day || e.VisitedDay < day || tick < e.VisitUntil || b.homeAt(e.Placement.Cell) != b.homeOf(id) {
		return e, false
	}
	if minute != b.secondOutStart(id, day) {
		return e, false
	}
	e.SecondOutDay, e.Outing, e.OutingDay, e.VisitedDay, e.VisitUntil = day, "", 0, day-1, 0
	return e, true
}

func (b *Town) secondOutStart(id string, day int64) int64 {
	return int64(secondOutFrom) + int64(seededSample(b.Seed, "dayoff/out/"+id, uint64(day))%secondOutSpread)
}

// validDaysOff checks the afternoon outing's mark.
func (b *Town) validDaysOff(id string, e SpatialEntity) error {
	if e.SecondOutDay == 0 {
		return nil
	}
	if !b.isTownsfolk(id) && !b.isStaffMember(id) || e.SecondOutDay < 0 {
		return fmt.Errorf("invalid day out for %q", id)
	}
	return nil
}
