// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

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
