// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Up since half past five, somebody's worse at three in the morning than somebody who got up
// at eleven; a nap puts it off; and people sleep in for a late shift.
func TestALongDay(t *testing.T) {
	t.Parallel()
	c := townForTimeOff(t, RealSeason, 7)
	b := c.town
	me := b.playerID()
	late := tickAt(3, 27*60)
	up := func(minute int64) SpatialEntity {
		e := b.Entities[me]
		e.Asleep, e.Hungry, e.Fatigue, e.WokeAt, e.RestedAt, e.AteBy = false, false, 0, tickAt(3, minute), tickAt(3, minute), late
		b.Entities[me] = e
		return e
	}
	early := up(5*60 + 30)
	b.now = late
	tired, line := b.BodyModifier(me, late), b.longDayLine(me, early, late)
	fresh := up(11 * 60)
	if rested := b.BodyModifier(me, late); tired >= rested || b.longDay(me, early, late) != 2 || b.longDay(me, fresh, late) == 2 {
		t.Fatal("tired", tired, "rested", rested)
	}
	if t.Log(line); !strings.Contains(line, "half past five") {
		t.Fatal(line)
	}
	early.SleptAt = tickAt(3, 15*60)
	b.napped(&early, awakeFrom(early), tickAt(3, 17*60))
	if b.longDay(me, early, late) == 2 {
		t.Fatal("a nap's no help")
	}
	lies, others := 0, 0
	for i := 1; i <= b.townsfolkCount(); i++ {
		id := b.TownsfolkID(i)
		for day := int64(2); day < 6; day++ {
			b.now = tickAt(day, 12*60)
			_, _, start, _, ok := b.workShiftOf(id)
			if !ok || b.offWork(id, day) {
				continue
			}
			wakes := b.ClockMinute(b.wakeTick(id, day-1))
			if wakes >= start {
				t.Fatal(id, "wakes at", wakes, "for", start)
			}
			if start < lateShift {
				others++
				continue
			}
			if lies++; wakes < 8*60 {
				t.Fatal(id, "is up at", wakes, "for a shift at", start)
			}
		}
	}
	if t.Log("late shifts", lies, "others", others); lies == 0 || others == 0 {
		t.Fatal("no late shifts to sleep in for")
	}
}
