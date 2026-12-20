// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Everyone has one or two free days in seven, not all the same days. On a
// free day a worker with colleagues stays off work; a place's only worker keeps
// working. On any day, whoever is free goes out again in the afternoon, and
// nobody leaves their shift for it.
func TestDaysOff(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	b := c.town
	days := map[int64]int{}
	for k := 1; k <= b.townsfolkCount(); k++ {
		id := b.TownsfolkID(k)
		n := 0
		for day := int64(1); day <= weekLength; day++ {
			if b.dayOff(id, day) {
				n++
				days[day]++
			}
			if n := b.visitLength(id, day); n < shortestVisit || n > longestVisit {
				t.Fatal("a visit of", n, "minutes", id)
			}
			if b.dayOff(id, day) != b.dayOff(id, day+weekLength) {
				t.Fatal("free days don't repeat weekly", id)
			}
		}
		if n < 1 || n > 2 {
			t.Fatal(id, "has", n, "free days in a week")
		}
		if bz := b.workplaceOf(id); bz != nil && bz.Worker == id && len(bz.Helpers) == 0 {
			for day := int64(1); day <= weekLength; day++ {
				if b.offWork(id, day) {
					t.Fatal("a place's only worker took a day off", id)
				}
			}
		}
	}
	if len(days) < 3 {
		t.Fatal("free days bunched together", days)
	}
	seconds, working := map[string]bool{}, 0
	for minute := range 2 * 24 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("d-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b = c.town
		tick := c.History()[len(c.History())-1].Tick
		for k := 1; k <= b.townsfolkCount(); k++ {
			id := b.TownsfolkID(k)
			if e := b.Entities[id]; e.SecondOutDay == townDay(tick) {
				b.now = tick
				if own, _, _, _, works := b.workShiftOf(id); works && e.Outing == own {
					t.Fatal("went out to their own workplace", id)
				}
				b.now = 0
				key := fmt.Sprint(townDay(tick), id)
				if !seconds[key] { // Just setting off.
					if b.tooTired(e) {
						t.Fatal("went out again without a rest", id)
					}
					b.now = tick
					_, _, from, to, works := b.workShiftOf(id)
					if m := b.ClockMinute(tick); works && !b.offWork(id, townDay(tick)) && m >= from && m < to {
						t.Fatal("went out in the middle of a shift", id)
					}
					b.now = 0
					if !b.dayOff(id, townDay(tick)) {
						working++
					}
				}
				seconds[key] = true
			}
		}
	}
	if len(seconds) == 0 || working == 0 {
		t.Fatal("nobody went out a second time, or only on free days", len(seconds), working)
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore:", err)
	}
	t.Log("free days by day", days, "second outings", len(seconds))
}

// Someone who calls at their workplace on a day off is only visiting: standing
// at their station doesn't put them on duty.
func TestADayOffIsNotWorked(t *testing.T) {
	t.Parallel()
	c := townOf(t, 7, TownTown, 0, nil)
	b := c.town
	worked, free := 0, 0
	for _, post := range b.staffPosts() {
		id := "town/" + post.LocalID()
		for day := int64(1); day <= weekLength; day++ {
			tick := (day-1)*minutesPerDay + 12*60 - dayStartMinute // Noon.
			goal, station := b.shiftStation(id, tick)
			if station == "" {
				continue
			}
			e := b.Entities[id]
			e.Seated, e.Fatigue, e.Placement = false, 0, Placement{Cell: goal}
			b.Entities[id] = e
			if off := b.offWork(id, day); off != (b.onDutyAt(id, tick) == "") {
				t.Fatal(id, "day", day, "off", off, "on duty", b.onDutyAt(id, tick))
			} else if off {
				free++
			} else {
				worked++
			}
		}
	}
	if worked == 0 || free == 0 {
		t.Fatal("worked", worked, "free", free)
	}
}

// Someone with tired legs sits down at home before going out again, and
// someone short of sleep stays in. Someone worn out by people stays home or
// walks alone, unless they're outgoing.
func TestTheTiredRestBeforeGoingOutAgain(t *testing.T) {
	t.Parallel()
	b := townOf(t, 7, TownTown, 0, nil).town
	quiet, company := map[string]int{}, 0
	for k := 1; k <= b.townsfolkCount(); k++ {
		id := b.TownsfolkID(k)
		day := int64(2)
		start := (day-1)*minutesPerDay + b.secondOutStart(id, day) - dayStartMinute
		later := start + b.minutesOf(id, restFirst)
		if later-start >= outingWindow {
			t.Fatal("rests too long to go out", id)
		}
		e := b.Entities[id]
		e.Placement, e.Seated, e.Fatigue, e.Exhausted = Placement{Cell: b.homeOf(id).Entry}, false, 0, false
		e.VisitedDay, e.VisitUntil, e.SecondOutDay = day, 0, 0
		goes := func(e SpatialEntity, tick int64) bool { _, ok := b.secondOuting(id, e, tick); return ok }
		if b.sitsFirst(id, e, start) || !goes(e, start) {
			t.Fatal("not tired, but didn't set off", id)
		}
		tired := e
		tired.Fatigue = fatigueLimit
		if !b.sitsFirst(id, tired, start) || goes(tired, start) {
			t.Fatal("tired, but didn't sit down first", id)
		}
		rested := e
		rested.Seated = true
		if goes(rested, later-1) || !goes(rested, later) {
			t.Fatal("didn't go out after the rest", id)
		}
		rested.Exhausted = true
		if goes(rested, later) {
			t.Fatal("went out short of sleep", id)
		}
		e.SecondOutDay, e.SocialWear, e.SocialWearFade = day, e.EmotionalEndurance, 1
		b.Entities[id] = e
		switch place := b.chooseOuting(id, start); {
		case e.Outgoing < outgoingLevel && place != outingHome && place != outingWalk:
			t.Fatal("worn out by people, and went to", place, id)
		case e.Outgoing < outgoingLevel:
			quiet[place]++
		case place != outingHome && place != outingWalk:
			company++
		}
	}
	if quiet[outingHome] == 0 || quiet[outingWalk] == 0 || company == 0 {
		t.Fatal("quiet", quiet, "company", company)
	}
}
