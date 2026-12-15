// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

// The first side (upper case) plays black, towards rank eight.
func openingDraughts() chessBoard {
	p := chessBoard{EnPassant: -1}
	for i := range p.Squares {
		p.Squares[i] = '.'
		if (i/8+i%8)%2 != 0 {
			continue
		}
		if i < 24 {
			p.Squares[i] = 'M'
		} else if i >= 40 {
			p.Squares[i] = 'm'
		}
	}
	return p
}
func (p chessBoard) describeDraughts(turn int) string {
	var lines []string
	colors := []string{"Black", "White"}
	for side, color := range colors {
		var men []string
		for i, c := range p.Squares {
			if pieceSide(c) != side {
				continue
			}
			name := squareName(i)
			if c|32 == 'k' {
				name = "king " + name
			}
			men = append(men, name)
		}
		lines = append(lines, color+": "+strings.Join(men, ", ")+".")
	}
	return strings.Join(lines, "\n") + "\n" + colors[turn] + " to move."
}
func (p chessBoard) draughtsMoves(side int) []boardMove {
	var jumps, steps []boardMove
	// Only complete sequences are legal. A man reaching the last row
	// stops immediately, even if the new king could jump back.
	var search func(chessBoard, int, string, int)
	search = func(pos chessBoard, from int, label string, n int) {
		piece := pos.Squares[from]
		man := piece|32 == 'm'
		extended := false
		for _, d := range rays[4:] {
			if man && d[1] != 1-2*side {
				continue
			}
			x, y := from%8+d[0], from/8+d[1]
			to := squareAt(x, y)
			if to < 0 {
				continue
			}
			q := pos
			jump := pieceSide(q.Squares[to]) == 1-side
			words := label
			if jump {
				landing := squareAt(x+d[0], y+d[1])
				if landing < 0 || q.Squares[landing] != '.' {
					continue
				}
				q.Squares[to] = '.'
				to = landing
				extended = true
				words += " jump to " + squareName(to)
			} else {
				if n > 0 || q.Squares[to] != '.' {
					continue
				}
				words += " to " + squareName(to)
			}
			q.Squares[from] = '.'
			q.Squares[to] = piece
			crown := man && to/8 == 7*(1-side)
			rank := 0
			if crown {
				q.Squares[to] = byte('K' + side*32)
				words += ", crowned"
				rank = 5
			}
			if jump {
				if crown {
					jumps = append(jumps, boardMove{words, q, rank + n + 1, true})
				} else {
					search(q, to, words, n+1)
				}
			} else {
				if to%8 >= 2 && to%8 <= 5 {
					rank++
				}
				steps = append(steps, boardMove{words, q, rank, man})
			}
		}
		if n > 0 && !extended {
			jumps = append(jumps, boardMove{label, pos, n, true})
		}
	}
	for i, c := range p.Squares {
		if pieceSide(c) != side {
			continue
		}
		label := squareName(i)
		if c|32 == 'k' {
			label = "king " + label
		}
		search(p, i, label, 0)
	}
	if len(jumps) > 0 {
		steps = jumps
	}
	slices.SortStableFunc(steps, func(a, b boardMove) int { return b.rank - a.rank })
	return steps
}
