// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Everyone has one or two free days in seven, not all the same days. On a
// free day a worker with colleagues stays off work, anyone goes out again in
// the afternoon, and visits last longer. A place's only worker keeps working.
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
				if b.visitLength(id, day) < dayOutVisitMin {
					t.Fatal("a short visit on a free day", id)
				}
			} else if b.visitLength(id, day) > longestVisit {
				t.Fatal("a long visit on a working day", id)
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
	seconds := map[string]bool{}
	for minute := range 2 * 24 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("d-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b = c.town
		tick := c.History()[len(c.History())-1].Tick
		for k := 1; k <= b.townsfolkCount(); k++ {
			id := b.TownsfolkID(k)
			if e := b.Entities[id]; e.SecondOutDay == townDay(tick) {
				if !b.dayOff(id, townDay(tick)) {
					t.Fatal("out a second time on a working day", id)
				}
				seconds[fmt.Sprint(townDay(tick), id)] = true
			}
		}
	}
	if len(seconds) == 0 {
		t.Fatal("nobody went out a second time")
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
