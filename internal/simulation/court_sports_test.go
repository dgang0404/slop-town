// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Each court sport plays through by hand and by roll, saves at every turn,
// ends when it's won, and goes to the better player more often than not.
func TestCourtSports(t *testing.T) {
	t.Parallel()
	b, first := sportPair(t, "tennis")
	me, other := b.playerID(), b.GivenID("partner")
	for _, s := range courtSports {
		name := s.name
		b.Contests = nil
		g, line := b.startContest(me, other, name, b.now)
		if strings.ContainsAny(line, "{}") || !strings.Contains(line, ". ") {
			t.Error("no rules told", line)
		}
		for i := 0; !g.Done; i++ {
			checkSportSave(t, b, g)
			if c := g.choices(); len(c) != 4 {
				t.Fatal(name, c)
			}
			g, line = playSportChoice(t, b, g, i%3) // Either play, and letting them play.
			if line == "" || strings.ContainsAny(line, "{}~|") || i > 400 {
				t.Fatal(name, g, line)
			}
			if i < 3 || g.Done {
				t.Log(name, strings.Split(line, "\n1.")[0])
			}
		}
		if !s.won(g.Score) {
			t.Fatal(name, "ended early", g)
		}
		b.installContest(g)
		if b.SportSkills[name][me] == 0 {
			t.Error(name, "no practice")
		}
		won := func(mine, theirs int) int {
			b.Contests, b.SportSkills = nil, map[string]map[string]int{name: {me: mine, other: theirs}}
			wins, turns := 0, 0
			for n := range int64(60) {
				g, _ := b.startContest(me, other, name, b.now+n*500)
				for !g.Done && turns < 60*400 {
					b.playContest(&g, "")
					turns++
				}
				if g.Score[0] > g.Score[1] {
					wins++
				}
			}
			t.Log(name, "practice", mine, "to", theirs, "won", wins, "of 60, turns a game", turns/60)
			return wins
		}
		less, even, more, most := won(1, 4), won(2, 2), won(4, 1), won(10, 1)
		if less >= even || even >= more || more > most || even == 0 || even == 60 || more-less > 45 || most < 45 {
			t.Error(name, "practice counts for too little or too much", less, even, more, most)
		}
		b.SportSkills = nil
	}
	if !slices.Contains(sportNames, first.Name) {
		t.Error("not a sport")
	}
}
