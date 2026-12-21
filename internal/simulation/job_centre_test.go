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
