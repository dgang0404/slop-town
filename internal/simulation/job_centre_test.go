// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestExchangeJobs(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge, StartingJob: -1}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	z := b.publicPlace("job-centre")
	if z == nil || !restores(t, b, c) {
		t.Fatal("missing exchange")
	}
	b.now = tickAt(1, 12*60)
	for _, id := range []string{b.playerID(), b.TownsfolkID(b.spareGrownUps("applicants")[0])} {
		e := b.Entities[id]
		e.Placement.Cell = z.Entry
		e.Asleep = false
		b.Entities[id] = e
		if len(b.notices(id)) == 0 {
			t.Fatal("no openings")
		}
		for _, n := range b.notices(id) {
			r, f := b.jobsAction(id, n.text)
			if f != nil {
				t.Fatal(n.text, f)
			}
			if r.entity.Contract == nil {
				continue
			}
			b.changePost(id, r.entity)
			b.Entities[id] = r.entity
			if !strings.Contains(n.text, b.jobTitle(*r.entity.Contract)) {
				t.Fatal("hired for a different job")
			}
			break
		}
		leaves := b.leaveChoices(id)
		if len(leaves) == 0 {
			t.Fatal("no job accepted")
		}
		r, f := b.jobsAction(id, leaves[0])
		if f == nil && r.entity.Leaving != nil {
			if r.entity.Contract == nil || r.entity.Leaving.End <= b.now {
				t.Fatal("lost the post before closing")
			}
			b.Entities[id] = r.entity
			b.finishNotice(id)
			r.entity = b.Entities[id]
		}
		if f != nil || r.entity.Contract != nil {
			t.Fatal("could not leave")
		}
		b.releasePost(id, r.entity)
		b.Entities[id] = r.entity
		if b.Career(id) != "" {
			t.Fatal("still employed")
		}
		if _, f := b.jobsAction(id, leaves[0]); f == nil {
			t.Fatal("left twice")
		}
	}
}

func TestNoticeFinishesAfterPay(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge, StartingJob: 1}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	id := b.playerID()
	desk := b.publicPlace("job-centre")
	e := b.Entities[id]
	e.Placement.Cell = desk.Entry
	e.Asleep = false
	b.Entities[id] = e
	for day := int64(1); day <= weekLength; day++ {
		b.now = tickAt(day, 12*60)
		_, _, start, end, ok := b.workShiftOf(id)
		if !ok || b.offWork(id, day) {
			continue
		}
		b.now = tickAt(day, max(start, int64(desk.Service.Opens*60)))
		if !b.exchangeOpen(id) || b.ClockMinute(b.now) >= end {
			continue
		}
		e.Attendance.Worked = day
		b.Entities[id] = e
		r, f := b.jobsAction(id, b.leaveChoices(id)[0])
		if f != nil || r.entity.Leaving == nil || r.entity.Contract == nil || r.entity.Leaving.End != tickAt(day, end) {
			t.Fatal("notice did not keep the shift", f)
		}
		b.Entities[id] = r.entity
		if len(b.leaveChoices(id)) != 0 {
			t.Fatal("two notices")
		}
		b.now = tickAt(day, end)
		b.townChanges(b.now)
		if x := b.Entities[id]; x.Money <= e.Money || x.Leaving != nil || x.Contract != nil || b.Career(id) != "" {
			t.Fatal("missing pay or job still held", x.Money, e.Money, b.Career(id))
		}
		return
	}
	t.Fatal("no overlap with exchange")
}
