// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// American football by hand and by roll, saved at every play, that ends when
// each has had their turns, scores both ways, and goes to the more practised
// more often than not.
func TestAmericanFootball(t *testing.T) {
	t.Parallel()
	b, _ := sportPair(t, gridironName)
	me, other := b.playerID(), b.GivenID("partner")
	b.Contests = nil
	g, line := b.startContest(me, other, gridironName, b.now)
	if strings.ContainsAny(line, "{}") || !strings.Contains(line, "Four downs") || !strings.Contains(line, "game of American football") {
		t.Error("no rules told", line)
	}
	plays := 0
	for ; !g.Done && plays < 300; plays++ {
		checkSportSave(t, b, g)
		c := g.choices()
		if mine := g.Drive.Done%2 == 0; len(c) != map[bool]int{true: 6, false: 5}[mine] {
			t.Fatal(c, g.Drive)
		}
		g, line = playSportChoice(t, b, g, plays%3)
		said := strings.Split(line, "\n1.")[0]
		if said == "" || strings.ContainsAny(said, "{}~|") || strings.Contains(said, "-") {
			t.Fatal(g, said)
		}
		if plays < 14 || g.Done {
			t.Log(said)
		}
	}
	if !g.Done {
		t.Fatal("never ended", g)
	}
	won := func(mine, theirs int) (wins int) {
		b.Contests, b.SportSkills = nil, map[string]map[string]int{gridironName: {me: mine, other: theirs}}
		turns, points, level, threes := 0, 0, 0, 0
		for n := range int64(80) {
			g, _ := b.startContest(me, other, gridironName, b.now+n*500)
			for !g.Done && turns < 80*300 {
				before := g.Score[0] + g.Score[1]
				b.playContest(&g, "")
				if !g.Done && !g.validGridiron() {
					t.Fatal("wouldn't load from a save", g)
				}
				if g.Score[0]+g.Score[1] == before+fieldGoal {
					threes++
				}
				turns++
			}
			points += g.Score[0] + g.Score[1]
			switch {
			case g.Score[0] > g.Score[1]:
				wins++
			case g.Score[0] == g.Score[1]:
				level++
			}
		}
		t.Log("practice", mine, "to", theirs, "won", wins, "level", level, "of 80; plays a game", turns/80, "points a game", float64(points)/80, "kicked goals", threes)
		return wins
	}
	less, even, most := won(1, 10), won(2, 2), won(10, 1)
	if less >= even || even >= most || less == 0 && most == 80 || most < 45 {
		t.Error("practice counts for too little or too much", less, even, most)
	}
}
