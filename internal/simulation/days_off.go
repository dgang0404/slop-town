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
//     with a quiet Sunday.
//
// On any day, whoever is free goes out a second time in the afternoon, once
// they're back from the first, and stays a seeded hour to two and a half.
// That was for free days only, with errands of ten to thirty minutes on the
// rest, and people were at home for most of the day (the owner, 19 December
// 2026: a livelier town). Work comes first: someone at their shift, or due at
// it, isn't free (townsfolkTurn).
const (
	weekLength                     = 7
	shortestVisit, longestVisit    = 60, 150      // Minutes a visit lasts.
	secondOutFrom, secondOutSpread = 13 * 60, 210 // Minutes: the afternoon outing sets off between 13:00 and 16:30.
)

// dayOff reports whether this is one of this person's free days.
func (b *Town) dayOff(id string, day int64) bool {
	if b.Entities[id].Contract == nil && !b.isTownsfolk(id) && !b.isStaffMember(id) || day < 1 {
		return false // Townsfolk, and the workplace's staff (step 3, part 3).
	}
	if b.covering(id, day) != nil {
		return false // Working somebody else's shift (shift_trade.go).
	}
	return b.freeSlot(id, (day-1)%weekLength)
}

// freeSlot is whether a day of the week, from 0 for the first, is one of somebody's free ones.
func (b *Town) freeSlot(id string, slot int64) bool {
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
	if b.closedForAWhile(b.workplaceOf(id)) || b.workDown(id) != nil {
		return true // Closed for a while (trouble.go).
	}
	if c := b.covering(id, day); c != nil {
		return b.coverSkipped(c) // shift_trade.go
	}
	if b.coveredOn(id, day) != nil {
		return true
	}
	if b.Entities[id].Contract != nil {
		return b.dayOff(id, day) || b.onTimeOff(id, day) // time_off.go
	}
	if !b.dayOff(id, day) {
		return b.onTimeOff(id, day)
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

// restFirst is how long someone whose legs are tired sits at home before the
// afternoon outing. It ends within the hour they have to set off in
// (outingWindow).
var restFirst = seededNumber{"rest first", 15, 45}

// tooTired reports whether someone needs a rest before going out again: their
// legs are tired, or they're short of sleep.
func (b *Town) tooTired(e SpatialEntity) bool { return e.Fatigue >= fatigueLimit || b.exhausted(e) }

// secondDue reports whether someone's afternoon outing is still to come, and
// they're at home to start it.
func (b *Town) secondDue(id string, e SpatialEntity, tick int64) bool {
	day := townDay(tick)
	return e.SecondOutDay != day && e.VisitedDay >= day && tick >= e.VisitUntil && b.homeAt(e.Placement.Cell) == b.homeOf(id)
}

// sitsFirst reports whether someone about to go out again sits down at home
// instead, for now.
func (b *Town) sitsFirst(id string, e SpatialEntity, tick int64) bool {
	return !e.Seated && b.tooTired(e) && b.ClockMinute(tick) == b.secondOutStart(id, townDay(tick)) && b.secondDue(id, e, tick)
}

// wantsQuiet reports whether people have worn someone out for the afternoon:
// they stay in, or walk on their own. An outgoing person recovers in company,
// so they go where they like (emotional_endurance.go).
func (b *Town) wantsQuiet(id string, day int64) bool {
	e := b.Entities[id]
	return e.SecondOutDay == day && b.wornOut(e) && e.Outgoing < outgoingLevel
}

// secondOuting starts the day's afternoon outing: once, after the first,
// from home, at the seeded minute, or after a rest if they were tired then.
// Someone still short of sleep stays in. It clears the day's outing so a new
// one is chosen (outings.go).
func (b *Town) secondOuting(id string, e SpatialEntity, tick int64) (SpatialEntity, bool) {
	day, minute := townDay(tick), b.ClockMinute(tick)
	start := b.secondOutStart(id, day)
	if minute != start && (!e.Seated || minute != start+b.minutesOf(id, restFirst)) {
		return e, false
	}
	if b.tooTired(e) || !b.secondDue(id, e, tick) {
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
