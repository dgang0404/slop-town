// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"reflect"
	"strings"
	"testing"
)

// Every game on the job arcade's list starts with a board, takes its moves
// and ends with a die, on easy and on hard; a wrong move is refused; and
// the real town is left exactly as it was (job_arcade.go).
func TestTheJobArcadePlaysEveryGame(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	before := b.Entities[b.playerID()]
	games := b.JobArcadeGames()
	if len(games) < 9 {
		t.Fatal("games missing from the list:", games)
	}
	for round, g := range games {
		for _, tier := range []int{0, 2} {
			p, opening, err := b.PracticeJobGame(g.Key, tier, round)
			if err != nil {
				t.Fatal(g.Key, err)
			}
			board := p.Board()
			if opening == "" || board == nil || board.Title == "" || len(board.Rows) == 0 {
				t.Fatal(g.Key, "no opening or board:", opening)
			}
			if g.Key == "post" && !strings.Contains(strings.Join(board.Rows, "\n"), " · ") {
				t.Fatal("the post round names no addresses:\n" + strings.Join(board.Rows, "\n"))
			}
			if said := p.Move("nonsense"); !strings.Contains(said, "not a move") || p.Over {
				t.Fatal(g.Key, "a wrong move taken:", said)
			}
			for n := 0; n < 60 && !p.Over; n++ {
				moves := p.Moves()
				if len(moves) == 0 || len(p.MoveLabels()) != len(moves) {
					t.Fatal(g.Key, "no moves on offer mid-game")
				}
				move := moves[0]
				if move == "undo" && len(moves) > 1 {
					move = moves[1]
				}
				if p.entry.kind == "making" && n > 3 {
					move = "stop"
				}
				p.Move(move)
			}
			if !p.Over || p.Die < 1 || p.Die > 20 {
				t.Fatal(g.Key, tier, "never ended with a die:", p.Die)
			}
		}
	}
	if !reflect.DeepEqual(before, b.Entities[b.playerID()]) || b.practiceTier != 0 {
		t.Fatal("practice changed the real town")
	}
	if _, _, err := b.PracticeJobGame("nope", 0, 0); err == nil {
		t.Fatal("a game that isn't on the list started")
	}
}
