// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

func TestJobsOpening(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	home := b.Entities[b.playerID()].Placement
	if len(b.StartingJobs()) == 0 {
		t.Fatal("no jobs")
	}
	for _, n := range []int{1, len(b.Postings), -1} {
		if err := b.startJob(n); err != nil {
			t.Fatal(err)
		}
		if (b.Career(b.playerID()) == "") != (n < 0) || b.Entities[b.playerID()].Placement != home || !restores(t, b, c) {
			t.Fatal(n)
		}
	}
}

func TestJobsSameApplication(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	b.startJob(-1)
	z := b.workplaceEntry()
	boss := b.Entities[z.Worker]
	boss.WakeAt = 0
	boss.Asleep = false
	boss.Placement.Cell = z.Entry
	b.Entities[z.Worker] = boss
	ids := []string{b.playerID()}
	for i := 1; i <= b.townsfolkCount(); i++ {
		id := b.TownsfolkID(i)
		if !b.isChild(id) && !b.employedAt(z, id) {
			ids = append(ids, id)
			break
		}
	}
	if len(ids) != 2 {
		t.Fatal("need another applicant")
	}
	for _, id := range ids {
		e := b.Entities[id]
		e.WakeAt = 0
		e.Asleep = false
		e.Placement.Cell = z.Entry
		b.Entities[id] = e
		yes, no := false, false
		for day := range 80 {
			result, fail := b.applyFor(id, int64(day)*minutesPerDay+1)
			if fail != nil || result.message == "" {
				t.Fatal(id, fail)
			}
			if result.entity.Contract == nil {
				no = true
			} else {
				yes = true
			}
		}
		if !yes || !no {
			t.Fatal(id, yes, no)
		}
	}
}

func TestJobsWeeks(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		for _, j := range b.Postings {
			start, end := b.contractedHours(id, j, b.businessOn(j.Floor))
			if start < 0 || end <= start || end > minutesPerDay {
				t.Fatal(j, start, end)
			}
		}
	}
}

func TestJobsEffortAndMeals(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		d := b.Postings[0].Duty
		fed, hungry, easy, between := 0, 0, 0, 0
		e := b.Entities[id]
		e.Asleep = false
		for tick := int64(1); tick < 300; tick++ {
			e.Hungry = false
			b.Entities[id] = e
			score := b.workCheck(id, d, tick, maxStat, 0)
			fed += score
			if score == partial {
				between++
			}
			easy += b.workCheck(id, d, tick, 1, 0)
			e.Hungry = true
			b.Entities[id] = e
			hungry += b.workCheck(id, d, tick, maxStat, 0)
		}
		if fed <= hungry || fed <= easy || between == 0 {
			t.Fatal(id, fed, hungry, easy, between)
		}
	}
}

func TestJobsChoices(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id := b.playerID()
	d := b.Postings[0].Duty
	d.Kind = "keeping"
	for _, mode := range []string{"choices", "sort"} {
		e := b.Entities[id]
		_, line, _ := b.taskChoice(id, &e, d, catalog.TaskWords{}, mode)
		b.Entities[id] = e
		if line == "" || len(b.TaskOptions(id)) != 3 || !restores(t, b, c) {
			t.Fatal(mode)
		}
		total := e.Choice.Total
		var score int
		for range total {
			score, line, _ = b.taskChoice(id, &e, d, catalog.TaskWords{}, e.Choice.Answer)
		}
		if line != "" || score != total {
			t.Fatal(mode, line, score)
		}
	}
}

func TestJobsChangePost(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	for _, j := range b.Postings {
		if j.Floor == b.InteriorID {
			continue
		}
		if len(b.hands) == 0 {
			continue
		}
		id := b.hands[0].ID
		e := b.Entities[id]
		b.appoint(id, &e, j)
		b.changePost(id, e)
		b.Entities[id] = e
		if b.handOf(id) != nil || b.workplaceOf(id) != b.businessOn(j.Floor) || !restores(t, b, c) {
			t.Fatal("old roster survived")
		}
		return
	}
	t.Fatal("fixture needs a hand and another job")
}

func TestJobsTwoEmployers(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	id := b.playerID()
	e := b.Entities[id]
	first := b.Postings[0]
	for _, other := range b.Postings {
		if other.Floor == first.Floor {
			continue
		}
		e.Contract = &first
		e.SecondJob = &other
		b.Entities[id] = e
		for day := int64(1); day <= weekLength; day++ {
			if b.offWork(id, day) {
				continue
			}
			j := first
			if day%2 == 0 {
				j = other
			}
			b.now = (day-1)*minutesPerDay + 1
			floor, _, _, end, ok := b.workShiftOf(id)
			if !ok || floor != j.Floor {
				t.Fatal(day, floor)
			}
			e = b.Entities[id]
			e.Attendance.Worked = day
			b.Entities[id] = e
			total := b.moneyTotal()
			b.shiftPay(id, j, (day-1)*minutesPerDay+end-dayStartMinute)
			if b.Entities[id].Money <= e.Money || b.moneyTotal() != total {
				t.Fatal("wages", day)
			}
		}
		if !restores(t, b, c) {
			t.Fatal("split week lost")
		}
		return
	}
	t.Fatal("need a second employer")
}

func TestJobsDeliveryRoster(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	to := b.InteriorID
	a, carrier := b.TownsfolkID(1), b.TownsfolkID(2)
	b.Dispatch = &DispatchPlan{Day: 1, Carrier: map[string]string{to: carrier}}
	for _, team := range [][]string{{a, carrier}, {carrier}} {
		if team[b.firstCarrier(to, team, 1)%uint64(len(team))] != carrier {
			t.Fatal("assignment moved")
		}
	}
	old := b.firstCarrier(to, []string{a, carrier}, 2)
	if !restores(t, b, c) {
		t.Fatal("dispatch plan")
	}
	b.Dispatch = nil
	if b.firstCarrier(to, []string{a, carrier}, 2) != old {
		t.Fatal("yesterday changed today")
	}
}
