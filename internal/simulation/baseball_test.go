// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Runners move on by a hit, and a walk moves only those with somebody behind.
func TestRunnersOnTheBases(t *testing.T) {
	t.Parallel()
	for _, k := range []struct {
		on    [3]bool
		bases int // Zero for a walk.
		after [3]bool
		runs  int
	}{
		{[3]bool{}, 1, [3]bool{true}, 0},
		{[3]bool{true, false, true}, 1, [3]bool{true, true}, 1},
		{[3]bool{true, true, true}, 2, [3]bool{false, true, true}, 2},
		{[3]bool{true, true, true}, 4, [3]bool{}, 4},
		{[3]bool{false, true}, 0, [3]bool{true, true}, 0},
		{[3]bool{true, false, true}, 0, [3]bool{true, true, true}, 0},
		{[3]bool{true, true, true}, 0, [3]bool{true, true, true}, 1},
	} {
		d := Diamond{On: k.on}
		runs := 0
		if k.bases == 0 {
			runs = d.walk()
		} else {
			runs = d.advance(k.bases)
		}
		if runs != k.runs || d.On != k.after {
			t.Error(k, d.On, runs)
		}
	}
}

// A game by hand and by roll, saved at every pitch, that ends when it should
// and goes to the more practised more often than not.
func TestBaseball(t *testing.T) {
	t.Parallel()
	b, _ := sportPair(t, "baseball")
	me, other := b.playerID(), b.GivenID("partner")
	b.Contests = nil
	g, line := b.startContest(me, other, "baseball", b.now)
	if strings.ContainsAny(line, "{}") || !strings.Contains(line, "Three strikes") {
		t.Error("no rules told", line)
	}
	pitches := 0
	for ; !g.Done && pitches < 500; pitches++ {
		checkSportSave(t, b, g)
		if c := g.choices(); len(c) != 5 || (c[0] == batMoves[0]) != (g.batting() == 0) {
			t.Fatal(c, g.Diamond)
		}
		g, line = playSportChoice(t, b, g, pitches%4) // Each of the three, and letting them play.
		said := strings.Split(line, "\n1.")[0]
		if said == "" || strings.ContainsAny(said, "{}~|") {
			t.Fatal(g, said)
		}
		if pitches < 12 || g.Done {
			t.Log(said)
		}
	}
	if !g.Done || !g.baseballOver() {
		t.Fatal("never ended", g)
	}
	won := func(mine, theirs int) (wins int) {
		b.Contests, b.SportSkills = nil, map[string]map[string]int{"baseball": {me: mine, other: theirs}}
		turns, runs, level := 0, 0, 0
		for n := range int64(80) {
			g, _ := b.startContest(me, other, "baseball", b.now+n*500)
			for !g.Done && turns < 80*500 {
				b.playContest(&g, "")
				turns++
			}
			runs += g.Score[0] + g.Score[1]
			switch {
			case g.Score[0] > g.Score[1]:
				wins++
			case g.Score[0] == g.Score[1]:
				level++
			}
		}
		t.Log("practice", mine, "to", theirs, "won", wins, "level", level, "of 80; pitches a game", turns/80, "runs a game", float64(runs)/80)
		return wins
	}
	less, even, most := won(1, 10), won(2, 2), won(10, 1)
	if less >= even || even >= most || less == 0 && most == 80 || most < 45 {
		t.Error("practice counts for too little or too much", less, even, most)
	}
}

// No one pitch or swing, kept to all game, beats somebody just like you.
func TestNoSurePlayInBaseball(t *testing.T) {
	t.Parallel()
	b, _ := sportPair(t, "baseball")
	me, other := b.playerID(), b.GivenID("partner")
	for _, id := range []string{me, other} {
		withTraits(b, id, func(e *SpatialEntity) { e.Strength, e.Coordination, e.Outgoing, e.Careful = 5, 5, 5, 5 })
	}
	for i := range 7 {
		bat, pitch, said := "", "", "as they come"
		if i < len(batMoves) {
			bat, said = batMoves[i], batMoves[i]
		} else if i < len(batMoves)+len(pitchMoves) {
			pitch = pitchMoves[i-len(batMoves)]
			said = pitch
		}
		won, lost, runs := 0, 0, [2]int{}
		for n := range int64(200) {
			b.Contests = nil
			g, _ := b.startContest(me, other, "baseball", b.now+n*500)
			for turn := 0; !g.Done && turn < 500; turn++ {
				move := pitch
				if g.batting() == 0 {
					move = bat
				}
				b.playContest(&g, move)
			}
			runs[0], runs[1] = runs[0]+g.Score[0], runs[1]+g.Score[1]
			if g.Score[0] > g.Score[1] {
				won++
			} else if g.Score[1] > g.Score[0] {
				lost++
			}
		}
		t.Log(said, "won", won, "lost", lost, "runs", runs)
		if won > 2*lost {
			t.Error("a sure thing:", said)
		}
	}
}
