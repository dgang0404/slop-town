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
		turn := 0
		for day := int64(1); day <= weekLength; day++ {
			if b.offWork(id, day) {
				continue
			}
			j := first // A day for each in turn.
			if turn++; turn%2 == 0 {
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

// The player keeps the jobs they have as they take more, up to three, each with days of its
// own every week, and leaves whichever they like.
func TestThreeJobs(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	id := b.playerID()
	b.now = tickAt(1, 12*60)
	e := b.Entities[id]
	e.setJobs(nil)
	var taken []string
	for _, j := range b.Postings {
		if e.worksOn(j.Floor) || len(taken) == mostJobs {
			continue
		}
		b.appoint(id, &e, j)
		taken = append(taken, j.Floor)
	}
	b.Entities[id] = e
	if len(taken) < mostJobs || len(e.jobs()) != mostJobs || e.Contract.Floor != taken[2] || e.ThirdJob.Floor != taken[0] {
		t.Fatal("jobs", taken, e.jobs())
	}
	for week := range int64(3) {
		days := map[string]int{}
		for d := int64(1); d <= weekLength; d++ {
			if day := week*weekLength + d; !b.offWork(id, day) {
				days[b.contractOn(id, day).Floor]++
			}
		}
		if len(days) != mostJobs {
			t.Fatal("a job with no days", days)
		}
	}
	scene := Scene{Observation: Observation{ObserverID: id}, tick: b.now}
	if lines := b.JobDays(scene); len(lines) != mostJobs {
		t.Fatal(lines)
	} else {
		t.Log(lines)
	}
	if _, no := b.askEmployer(id, b.now, b.businessOn(taken[0]), true); no == nil || no.code != "action_unavailable" {
		t.Fatal("a fourth job")
	}
	if !restores(t, b, c) {
		t.Fatal("three jobs lost")
	}
	if leaves := b.leaveChoices(id); len(leaves) != mostJobs {
		t.Fatal(leaves)
	}
	endJob(&e, 1)
	if len(e.jobs()) != 2 || e.Contract.Floor != taken[2] || e.SecondJob.Floor != taken[0] {
		t.Fatal("left the wrong one")
	}
}

// Some townsfolk keep a job beside a new one, and some don't.
func TestTownsfolkWithTwoJobs(t *testing.T) {
	t.Parallel()
	c := townForTimeOff(t, RealSeason, 7)
	b := c.town
	b.now = tickAt(3, 12*60)
	kept, left := 0, 0
	for i := 1; i <= b.townsfolkCount(); i++ {
		id := b.TownsfolkID(i)
		old, works := b.ownPost(id)
		if !works || old.Duty.Action == "" || b.isChild(id) {
			continue
		}
		for _, j := range b.Postings {
			if j.Floor == old.Floor {
				continue
			}
			e := b.Entities[id]
			b.appoint(id, &e, j)
			if len(e.jobs()) == 2 {
				kept++
			} else {
				left++
			}
			break
		}
	}
	if t.Log("kept", kept, "left", left); kept == 0 || left == 0 {
		t.Fatal("all the same")
	}
}

func TestCurrentEmployerNotOffered(t *testing.T) {
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	if err := b.startJob(1); err != nil {
		t.Fatal(err)
	}
	z := b.businessOn(b.Postings[0].Floor)
	for _, id := range []string{b.playerID(), z.Worker} {
		e := b.Entities[id]
		e.Asleep, e.WakeAt, e.Placement.Cell = false, 0, z.Entry
		b.Entities[id] = e
		opts, err := c.AvailableActions(id)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range opts {
			if o.Action == ActionApply {
				t.Fatal("application offered at own job", id)
			}
		}
		_, fail := b.applyFor(id, 1)
		if fail == nil || fail.message != b.phrase("fail-job-here", "You already work here.") {
			t.Fatal("expected explanation for current employee", id, fail)
		}
	}
}
