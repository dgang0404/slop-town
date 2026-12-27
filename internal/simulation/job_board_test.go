// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// TestJobGamesHavePieces: every job game in the arcade has something to draw
// and a line on how it's played, each piece is a move on offer, and the
// answer isn't in it.
func TestJobGamesHavePieces(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	for _, g := range b.JobArcadeGames() {
		for tier := range 3 {
			p, _, err := b.PracticeJobGame(g.Key, tier, 1)
			if err != nil {
				t.Fatal(err)
			}
			for go_ := 0; !p.Over; go_++ {
				board := p.Board()
				if board == nil || board.Job == nil {
					t.Fatal(g.Key, "has nothing to draw")
				}
				j, moves := board.Job, p.Moves()
				var pieces []string
				for _, h := range j.Holes {
					pieces = append(pieces, h.Move)
				}
				for _, s := range j.Stops {
					if !s.Done {
						pieces = append(pieces, s.Move)
					}
				}
				for _, s := range j.Spots {
					pieces = append(pieces, s.Move)
				}
				if j.Line > 0 {
					pieces = moves[:1]
				}
				if j.How == "" || j.Ask == "" || len(pieces) == 0 || strings.ContainsAny(j.How+j.Ask, "{}") {
					t.Fatal(g.Key, "draws", *j)
				}
				for _, m := range pieces {
					if !slices.Contains(moves, m) {
						t.Fatal(g.Key, "draws", m, "but the moves are", moves)
					}
				}
				if tier > 0 && j.Next != 0 {
					t.Fatal(g.Key, "gives away what comes next off easy")
				}
				move := pieces[0]
				if j.Line > 0 && j.Nudge == 0 && j.Level >= j.From {
					move = "stop"
				}
				p.Move(move)
				if go_ > 40 {
					t.Fatal(g.Key, "never ends")
				}
			}
		}
	}
}

// TestAnyBoardMoveCanBePressed: the window has every legal chess and draughts
// move, on the player's turn only, and one the menu's page doesn't show is
// still a move.
func TestAnyBoardMoveCanBePressed(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	id := b.playerID()
	for _, name := range []string{"chess", "draughts"} {
		g := Contest{Name: name, Players: [2]string{id, b.TownsfolkID(1)}}
		board := b.boardWindow(g, id, name)
		_, moves, _ := g.position()
		if len(board.Moves) != len(moves) || len(moves) <= movePage || board.Last != "" {
			t.Fatal(name, "offers", board.Moves)
		}
		off := board.Moves[len(board.Moves)-1]
		if slices.Contains(g.choices(), off) || !g.boardMove(off) || g.boardMove("pawn e2 to e6") {
			t.Fatal(name, "wouldn't take", off)
		}
		b.boardTurn(&g, off, id, 0, 1)
		g.Turn = 1
		if board = b.boardWindow(g, id, name); len(board.Moves) != 0 || board.Last != off {
			t.Fatal(name, "after a move:", board.Moves, board.Last)
		}
	}
}
