// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestChessLegal(t *testing.T) {
	var count func(chessBoard, int, int) int
	count = func(p chessBoard, s, d int) int {
		if d == 0 {
			return 1
		}
		n := 0
		for _, m := range p.legal(s) {
			n += count(m.next, 1-s, d-1)
		}
		return n
	}
	if n := count(openingChess(), 0, 3); n != 8902 {
		t.Fatal(n)
	}
	g := Contest{Name: "chess"}
	if len(g.boardChoices()) > 8 || !strings.Contains(g.browse("position"), "king e1") {
		t.Fatal(g)
	}
	g.browse("more moves…")
	if !g.validPosition() || !slices.Contains(g.boardChoices(), "first moves") {
		t.Fatal(g)
	}
	g.Page = 0
	g.Moves = []string{"pawn f2 to f3", "pawn e7 to e5", "pawn g2 to g4", "queen d8 to h4"}
	if _, _, end := g.position(); end != "Checkmate." {
		t.Fatal(end)
	}
	g.Round = 4
	if g.validPosition() {
		t.Fatal("ended game restored")
	}
	g.Moves = []string{"king e1 to h8"}
	g.Round = 1
	g.Turn = 1
	if g.validPosition() {
		t.Fatal("impossible move")
	}
}
func TestChessSpecialMoves(t *testing.T) {
	p := openingChess()
	p.Squares[5] = '.'
	p.Squares[6] = '.'
	has := func(label string) bool {
		return slices.ContainsFunc(p.legal(0), func(m boardMove) bool { return m.words == label })
	}
	if !has("castle kingside") {
		t.Fatal("castle")
	}
	p.Squares[13] = 'r'
	if has("castle kingside") {
		t.Fatal("castled through check")
	}
	p = openingChess()
	p.Squares[48] = 'P'
	p.Squares[56] = '.'
	p.Rights[2] = false
	if !has("pawn a7 to a8, promote to knight") {
		t.Fatal("promotion")
	}
	p = openingChess()
	p.Squares[36] = 'P'
	p.Squares[35] = 'p'
	p.EnPassant = 43
	if !has("pawn e5 to d6, taking pawn") {
		t.Fatal("en passant")
	}
}
