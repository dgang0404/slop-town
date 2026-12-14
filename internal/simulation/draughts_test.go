// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestDraughts(t *testing.T) {
	p := openingDraughts()
	if len(p.draughtsMoves(0)) != 7 {
		t.Fatal("opening")
	}
	for i := range p.Squares {
		p.Squares[i] = '.'
	}
	p.Squares[0] = 'M'
	p.Squares[6] = 'M'
	p.Squares[9] = 'm'
	p.Squares[27] = 'm'
	moves := p.draughtsMoves(0)
	if len(moves) != 1 || moves[0].words != "a1 jump to c3 jump to e5" || moves[0].next.Squares[27] != '.' {
		t.Fatal(moves)
	}
	for i := range p.Squares {
		p.Squares[i] = '.'
	}
	p.Squares[40] = 'M'
	p.Squares[49] = 'm'
	p.Squares[51] = 'm'
	m := p.draughtsMoves(0)
	if len(m) != 1 || m[0].next.Squares[58] != 'K' || !strings.Contains(m[0].words, "crowned") || len(m[0].next.draughtsMoves(0)) != 1 {
		t.Fatal(m)
	}
	g := Contest{Name: "draughts", Round: 1, Turn: 1, Moves: []string{"a3 to b4"}}
	if !g.validPosition() {
		t.Fatal(g)
	}
	g.Moves[0] = "a3 to b2"
	if g.validPosition() {
		t.Fatal("backward man")
	}
}
