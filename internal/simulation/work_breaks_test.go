// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestJobsCounter(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	for i := range b.Businesses {
		z := &b.Businesses[i]
		if b.notShop(z) {
			continue
		}
		id := z.Worker
		e := b.Entities[id]
		e.Asleep = false
		e.Placement.Cell = z.Entry
		b.Entities[id] = e
		if !b.serves(z, id, 1) {
			t.Fatal("no service")
		}
		b.pause(id, &e, ActionToilet, 1)
		b.Entities[id] = e
		if span := b.breakLength(id, ActionToilet); b.serves(z, id, span) || !b.serves(z, id, 1+span) {
			t.Fatal("break coverage")
		}
		return
	}
	t.Fatal("no shop")
}

func TestJobsStanding(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	z := b.workplaceEntry()
	id := b.playerID()
	e := b.Entities[id]
	e.Placement.Cell = z.Entry
	b.Entities[id] = e
	boss := b.Entities[z.Worker]
	boss.Asleep = false
	boss.WakeAt = 0
	boss.Careful = maxStat
	boss.Placement.Cell = z.Entry
	b.Entities[z.Worker] = boss
	tick := int64(1)
	for ; tick < weekLength*minutesPerDay; tick++ {
		if _, _, _, ok := b.shiftHere(id, tick); ok {
			break
		}
	}
	if tick >= weekLength*minutesPerDay {
		t.Fatal("no shift")
	}
	b.now = tick
	b.recordBreak(id, &e, tick, ActionRest, 15, false)
	b.recordBreak(id, &e, tick, ActionToilet, 100, true)
	if e.Attendance.Notices != 0 {
		t.Fatal("ordinary break counted")
	}
	b.recordBreak(id, &e, tick, ActionRest, 100, false)
	if e.Attendance.Notices != 1 {
		t.Fatal("excess not noticed")
	}
	pay := b.wageOf(z.FloorID, id)
	for range 20 {
		b.review(id, &e, mishap, tick)
	}
	b.Entities[id] = e
	if b.standing(id) != Unsatisfactory || b.Career(id) == "" {
		t.Fatal("poor standing")
	}
	for range 40 {
		b.review(id, &e, fine, tick)
	}
	b.Entities[id] = e
	if b.standing(id) != BeyondSatisfactory || b.wageOf(z.FloorID, id) <= pay || !b.keyHolder(z, id) {
		t.Fatal("trust or raise missing")
	}
}

func TestJobsRefusal(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for i := range b.Businesses {
		z := &b.Businesses[i]
		if b.notShop(z) {
			continue
		}
		for _, id := range []string{b.playerID(), b.TownsfolkID(1), b.TownsfolkID(2)} {
			if id == z.Worker {
				continue
			}
			for _, who := range []string{id, z.Worker} {
				e := b.Entities[who]
				e.Asleep = false
				e.WakeAt = 0
				e.Placement.Cell = z.Entry
				b.Entities[who] = e
			}
			b.refuseService(Event{Kind: "actor_attacked", ActorID: id, Tick: 1, Payload: EventPayload{Target: z.Worker}})
			if !b.barred(id, z, 2) || b.barred(id, z, minutesPerDay*30) {
				t.Fatal(id)
			}
		}
		return
	}
	t.Fatal("no shop")
}
