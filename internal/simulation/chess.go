// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Squares run a1 to h8. Capitals are white. Castling rights belong to
// the original rooks, in order a1, h1, a8, h8.
type chessBoard struct {
	Squares   [64]byte
	Rights    [4]bool
	EnPassant int
}

func openingChess() chessBoard {
	p := chessBoard{Rights: [4]bool{true, true, true, true}, EnPassant: -1}
	copy(p.Squares[:], "RNBQKBNRPPPPPPPP................................pppppppprnbqkbnr")
	return p
}
func squareName(i int) string { return fmt.Sprintf("%c%d", 'a'+i%8, 1+i/8) }

var chessPieces = map[byte]string{'p': "pawn", 'k': "king", 'q': "queen", 'b': "bishop", 'n': "knight", 'r': "rook"}

func pieceSide(c byte) int {
	if c == '.' {
		return -1
	}
	if c < 'a' {
		return 0
	}
	return 1
}
func squareAt(x, y int) int {
	if x < 0 || x > 7 || y < 0 || y > 7 {
		return -1
	}
	return y*8 + x
}

var rays = [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
var leaps = [][2]int{{1, 2}, {2, 1}, {-1, 2}, {-2, 1}, {1, -2}, {2, -1}, {-1, -2}, {-2, -1}}

func (p chessBoard) attacked(s, by int) bool {
	for _, d := range leaps {
		j := squareAt(s%8+d[0], s/8+d[1])
		if j >= 0 && pieceSide(p.Squares[j]) == by && p.Squares[j]|32 == 'n' {
			return true
		}
	}
	for i, d := range rays {
		for n := 1; ; n++ {
			j := squareAt(s%8+d[0]*n, s/8+d[1]*n)
			if j < 0 {
				break
			}
			c := p.Squares[j]
			if c == '.' {
				continue
			}
			if pieceSide(c) == by {
				c |= 32
				if c == 'q' || c == 'r' && i < 4 || c == 'b' && i >= 4 || n == 1 && (c == 'k' || c == 'p' && i >= 4 && d[1] == 2*by-1) {
					return true
				}
			}
			break
		}
	}
	return false
}
func (p chessBoard) check(side int) bool {
	king := byte('K' + 32*side)
	i := slices.Index(p.Squares[:], king)
	return i < 0 || p.attacked(i, 1-side)
}

type boardMove struct {
	words string
	next  chessBoard
	rank  int
	reset bool
}

func (p chessBoard) legal(side int) []boardMove {
	var moves []boardMove
	for from, c := range p.Squares {
		if pieceSide(c) != side {
			continue
		}
		kind := c | 32
		add := func(to int, promo byte) {
			q := p
			q.EnPassant = -1
			capture := q.Squares[to]
			q.Squares[from] = '.'
			q.Squares[to] = c
			if kind == 'p' {
				if to == p.EnPassant {
					j := from/8*8 + to%8
					capture = q.Squares[j]
					q.Squares[j] = '.'
				}
				if to-from == 16 || from-to == 16 {
					q.EnPassant = (from + to) / 2
				}
				if promo != 0 {
					q.Squares[to] = promo - byte(32*(1-side))
				}
			}
			castle := kind == 'k' && (to-from == 2 || from-to == 2)
			if castle {
				rook := from - 4
				if to > from {
					rook = from + 3
				}
				q.Squares[(to+from)/2] = q.Squares[rook]
				q.Squares[rook] = '.'
			}
			for i, r := range []int{0, 7, 56, 63} {
				if from == r || to == r || kind == 'k' && i/2 == side {
					q.Rights[i] = false
				}
			}
			if q.check(side) {
				return
			}
			words := chessPieces[kind] + " " + squareName(from) + " to " + squareName(to)
			rank := 0
			if capture != '.' {
				words += ", taking " + chessPieces[capture|32]
				rank = 10 + strings.IndexByte("pnbrq", capture|32)*4
				if q.attacked(to, 1-side) {
					rank -= strings.IndexByte("pnbrqk", kind) * 4
				}
			}
			if castle {
				words = "castle kingside"
				if from > to {
					words = "castle queenside"
				}
				rank += 8
			}
			if promo != 0 {
				words += ", promote to " + chessPieces[promo]
				rank += 12 + strings.IndexByte("nbrq", promo)*4
			}
			if to%8 >= 2 && to%8 <= 5 && to/8 >= 2 && to/8 <= 5 {
				rank += 3
			}
			if q.check(1 - side) {
				rank += 5
			}
			moves = append(moves, boardMove{words, q, rank, capture != '.' || kind == 'p'})
		}
		x, y := from%8, from/8
		if kind == 'p' {
			step := 1 - 2*side
			for dx := -1; dx <= 1; dx++ {
				to := squareAt(x+dx, y+step)
				if to < 0 {
					continue
				}
				if dx == 0 {
					if p.Squares[to] != '.' {
						continue
					}
					if y == 1+side*5 && p.Squares[to+step*8] == '.' {
						add(to+step*8, 0)
					}
				} else if pieceSide(p.Squares[to]) != 1-side && to != p.EnPassant {
					continue
				}
				if to/8 == 0 || to/8 == 7 {
					for _, choice := range []byte("qrbn") {
						add(to, choice)
					}
				} else {
					add(to, 0)
				}
			}
			continue
		}
		dirs := rays
		switch kind {
		case 'n':
			dirs = leaps
		case 'b':
			dirs = rays[4:]
		case 'r':
			dirs = rays[:4]
		}
		for _, d := range dirs {
			for n := 1; ; n++ {
				to := squareAt(x+d[0]*n, y+d[1]*n)
				if to < 0 || pieceSide(p.Squares[to]) == side {
					break
				}
				add(to, 0)
				if kind == 'k' || kind == 'n' || p.Squares[to] != '.' {
					break
				}
			}
		}
		if kind == 'k' && !p.check(side) {
			for i, step := range []int{-1, 1} {
				if !p.Rights[2*side+i] || p.Squares[from+step] != '.' || p.Squares[from+2*step] != '.' || step < 0 && p.Squares[from-3] != '.' || p.attacked(from+step, 1-side) {
					continue
				}
				add(from+2*step, 0)
			}
		}
	}
	slices.SortStableFunc(moves, func(a, b boardMove) int { return b.rank - a.rank })
	return moves
}
func (p chessBoard) describe(side int) string {
	var lines []string
	for i, color := range []string{"white", "black"} {
		var pieces []string
		for j, c := range p.Squares {
			if pieceSide(c) == i {
				pieces = append(pieces, chessPieces[c|32]+" "+squareName(j))
			}
		}
		lines = append(lines, capitalized(color)+": "+strings.Join(pieces, ", ")+".")
	}
	return strings.Join(lines, "\n") + "\n" + capitalized([]string{"white", "black"}[side]) + " to move."
}
func (p chessBoard) bare() bool {
	minors, bishopColor := 0, -1
	knight := false
	for j, c := range p.Squares {
		switch c | 32 {
		case '.', 'k':
		case 'n':
			minors++
			knight = true
		case 'b':
			minors++
			color := (j/8 + j%8) % 2
			if bishopColor != -1 && bishopColor != color {
				return false
			}
			bishopColor = color
		default:
			return false
		}
	}
	return minors <= 1 || !knight
}
