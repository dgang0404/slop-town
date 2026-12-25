// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// taskOfKind is a street business's task of one kind.
func taskOfKind(t *testing.T, kind string) (catalog.Duty, catalog.TaskWords) {
	t.Helper()
	rows, err := lexicon.StreetBusinesses()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		for _, task := range row.Work {
			if task.Duty.Kind == kind {
				return task.Duty, task.Words
			}
		}
	}
	t.Fatal("no task of kind", kind)
	return catalog.Duty{}, catalog.TaskWords{}
}

// bestMove is the move a player who reads the board well makes.
func bestMove(b *Town, q TaskChoice) string {
	g := q.Game
	key := jobGameKey(player, q)
	switch g.Kind {
	case "keeping":
		return fmt.Sprint(b.jobRightHole(key, *g, b.jobItem(key, g.Step)))
	case "carrying":
		best, want := b.jobBestRoute(player, q), 0
		var try func(order []int) bool
		try = func(order []int) bool {
			if len(order) == g.Spots {
				if b.jobRoute(player, q, order) == best {
					want = order[len(g.Places)]
					return true
				}
				return false
			}
			for i := 0; i < g.Spots; i++ {
				if !containsInt(order, i) && try(append(append([]int{}, order...), i)) {
					return true
				}
			}
			return false
		}
		try(append([]int{}, g.Places...))
		return fmt.Sprint(want + 1)
	case "making":
		if g.Level+b.jobPour(key, g.Step) <= jobLine {
			return "more"
		}
		return "stop"
	case "tending":
		d, best, pick := b.jobDrift(key, g.Step), 99, "hold"
		for _, m := range []string{"up", "down", "hold"} {
			v := map[string]int{"up": jobNudge, "down": -jobNudge, "hold": 0}[m]
			if off := abs(g.Level + v + d - jobLine/2); off < best {
				best, pick = off, m
			}
		}
		return pick
	case "watching":
		return fmt.Sprint(b.rangeFor(fmt.Sprintf("%s/watch/%d", key, g.Step), 0, g.Spots-1) + 1)
	}
	return ""
}

func containsInt(list []int, n int) bool {
	for _, x := range list {
		if x == n {
			return true
		}
	}
	return false
}

// playJobGame plays one game through, by a strategy, and gives the die it
// came to and everything said.
func playJobGame(t *testing.T, b *Town, d catalog.Duty, m catalog.TaskWords, move func(TaskChoice) string) (int, string) {
	t.Helper()
	e := b.Entities[player]
	e.Choice = TaskChoice{}
	_, prompt, _, playing := b.jobGameTurn(player, &e, d, m, "game")
	if !playing || prompt == "" || e.Choice.Game == nil {
		t.Fatal(d.Kind, "no game started:", prompt)
	}
	text := prompt
	for i := 0; i < 40; i++ {
		b.Entities[player] = e
		if board := b.gameBoard(player); board == nil || len(board.Rows) == 0 || board.Title == "" {
			t.Fatal(d.Kind, "no board while playing")
		}
		if opts := b.TaskOptions(player); len(opts) < 2 || opts[len(opts)-1].Say != "let my character do it" {
			t.Fatal(d.Kind, "moves not on the menu:", opts)
		}
		die, prompt, said, playing := b.jobGameTurn(player, &e, d, m, move(e.Choice))
		if !playing {
			t.Fatal(d.Kind, "game dropped")
		}
		text += "\n" + said + prompt
		if die > 0 {
			if e.Choice.Game != nil {
				t.Fatal(d.Kind, "game kept after it ended")
			}
			return die, text
		}
	}
	t.Fatal(d.Kind, "never ended:", text)
	return 0, ""
}

// Each kind's game, played well, counts as a good roll; played badly, it
// doesn't. A perfect game is a natural 20 and no better.
func TestJobGamesPlayWellAndBadly(t *testing.T) {
	t.Parallel()
	for _, level := range []string{Easy, Medium, Hard} {
		c := villageAt(t, level, 42)
		b := c.town
		for _, kind := range jobGameKinds {
			d, m := taskOfKind(t, kind)
			good, said := playJobGame(t, b, d, m, func(q TaskChoice) string { return bestMove(b, q) })
			want := 20
			if kind == "making" {
				want = 17 // In the band, if not always at the line.
			}
			if good < want {
				t.Errorf("%s %s played well came to %d:\n%s", level, kind, good, said)
			}
			bad, said := playJobGame(t, b, d, m, func(q TaskChoice) string {
				switch kind {
				case "making":
					return "more"
				case "tending":
					return map[bool]string{true: "up", false: "down"}[q.Game.Level >= jobLine/2]
				case "carrying":
					for i := q.Game.Spots - 1; i >= 0; i-- {
						if !containsInt(q.Game.Places, i) {
							return fmt.Sprint(i + 1)
						}
					}
				}
				best := bestMove(b, q)
				if best == "1" {
					return "2"
				}
				return "1"
			})
			if bad >= good && kind != "carrying" {
				t.Errorf("%s %s played badly came to %d, well %d:\n%s", level, kind, bad, good, said)
			}
		}
	}
}

// On easy there's a hint and the last move can be taken back; from hard a
// costly mistake spoils the work, a natural 1.
func TestJobGamesByDifficulty(t *testing.T) {
	t.Parallel()
	d, m := taskOfKind(t, "making")
	easy := villageAt(t, Easy, 42).town
	e := easy.Entities[player]
	_, prompt, _, _ := easy.jobGameTurn(player, &e, d, m, "game")
	if !strings.Contains(prompt, "The next go adds") {
		t.Fatal("no hint on easy:", prompt)
	}
	easy.jobGameTurn(player, &e, d, m, "more")
	level := e.Choice.Game.Level
	_, prompt, _, _ = easy.jobGameTurn(player, &e, d, m, "undo")
	if e.Choice.Game.Level != 0 || level == 0 || !strings.Contains(prompt, "take the last one back") {
		t.Fatal("undo didn't take it back:", level, e.Choice.Game.Level, prompt)
	}
	hard := villageAt(t, Hard, 42).town
	h := hard.Entities[player]
	_, prompt, _, _ = hard.jobGameTurn(player, &h, d, m, "game")
	if strings.Contains(prompt, "The next go adds") {
		t.Fatal("a hint on hard:", prompt)
	}
	for i := 0; i < 20; i++ {
		die, _, said, _ := hard.jobGameTurn(player, &h, d, m, "more")
		if die > 0 {
			if die != 1 || !strings.Contains(said, "spoilt") {
				t.Fatal("going over on hard isn't a spoilt pot:", die, said)
			}
			break
		}
		if _, p, _, _ := hard.jobGameTurn(player, &h, d, m, "undo"); !strings.Contains(p, "no taking that back") {
			t.Fatal("undo on hard:", p)
		}
	}
	// Serving has no game.
	sd, sm := taskOfKind(t, "serving")
	_, prompt, _, playing := hard.jobGameTurn(player, &h, sd, sm, "game")
	if !playing || !strings.Contains(prompt, "no game") || h.Choice.Game != nil {
		t.Fatal("serving offered a game:", prompt)
	}
}

// The die a game gives stands in for the check's roll: the character's
// stats still count, and a game's 20 is no better than a rolled 20.
func TestAJobGameStandsInForTheDie(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Medium, 42).town
	d, _ := taskOfKind(t, "keeping")
	for tick := int64(1); tick < 200; tick++ {
		if got := b.workCheckDie(player, d, tick, maxStat, 0, 20); got < sound {
			t.Fatal("a natural 20 from a game failed:", got)
		}
		if got := b.workCheckDie(player, d, tick, maxStat, 0, 1); got > poor {
			t.Fatal("a natural 1 from a game passed:", got)
		}
	}
}
