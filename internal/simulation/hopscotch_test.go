// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestHopscotch(t *testing.T) {
	b, id, other := childContest(t, "hopscotch")
	g, _ := b.startContest(id, other, "hopscotch", 120)
	bad := g
	bad.Score[0] = 2
	if bad.validPosition() {
		t.Fatal("advanced without a throw")
	}
	missed := false
	for !g.Done && g.Round < 200 {
		if !g.validPosition() {
			t.Fatal(g)
		}
		before := g.Score
		b.playContest(&g, g.choices()[g.Round%2])
		missed = missed || before == g.Score
	}
	if !missed || !g.Done || g.validPosition() || g.Score[1-g.Turn] != g.Goal {
		t.Fatal(g)
	}
}
