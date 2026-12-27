// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
)

func (b *Town) boardInUse(cell CellPosition) bool {
	for _, g := range b.Contests {
		if boardGame(g.Name) {
			if at, _, ok := b.gameTable(g.Players[0]); ok && at == cell {
				return true
			}
		}
	}
	return false
}
func (b *Town) sameTable(a, c string) bool {
	x, _, ok := b.gameTable(a)
	y, _, other := b.gameTable(c)
	return ok && other && x == y
}
func (b *Town) tableFree(id, name string) bool {
	at, _, ok := b.cardTable(id)
	return ok && !(b.Poker != nil && b.Poker.Cell == at || b.Bridge != nil && b.Bridge.Cell == at || b.Euchre != nil && b.Euchre.Cell == at)
}

func boardGame(name string) bool { return name == "chess" || name == "draughts" }

const movePage = 5

// Rebuild from accepted moves. No saved move can teleport a piece or
// restore a right to castle. Repetition includes the side to move.
func (g Contest) position() (chessBoard, []boardMove, string) {
	p := openingChess()
	draughts := g.Name == "draughts"
	limit := 100
	if draughts {
		p = openingDraughts()
		limit = 80
	}
	counts := [2]map[chessBoard]int{{}, {}}
	quiet := 0
	for i := 0; ; i++ {
		side := i % 2
		var moves []boardMove
		if draughts {
			moves = p.draughtsMoves(side)
		} else {
			moves = p.legal(side)
		}
		if len(moves) == 0 {
			if draughts {
				return p, nil, []string{"White", "Black"}[side] + " wins."
			}
			if p.check(side) {
				return p, nil, "Checkmate."
			}
			return p, nil, "Stalemate."
		}
		key := p
		if key.EnPassant >= 0 && !slices.ContainsFunc(moves, func(m boardMove) bool { return m.next.Squares[key.EnPassant]|32 == 'p' }) {
			key.EnPassant = -1
		}
		counts[side][key]++
		if quiet >= limit || counts[side][key] >= 3 || !draughts && p.bare() {
			return p, nil, "The game is drawn."
		}
		if i == len(g.Moves) {
			return p, moves, ""
		}
		j := slices.IndexFunc(moves, func(m boardMove) bool { return m.words == g.Moves[i] })
		if j < 0 {
			return p, nil, "Invalid move."
		}
		p = moves[j].next
		quiet++
		if moves[j].reset {
			quiet = 0
		}
	}
}
func (g Contest) validBoardGame() bool {
	if g.Turn != g.Round%2 || g.Round != len(g.Moves) || g.Score != [2]int{} || g.Page < 0 || g.Page > 50 {
		return false
	}
	_, moves, _ := g.position()
	return g.Page*movePage < len(moves)
}
func (g Contest) boardChoices() []string {
	_, moves, _ := g.position()
	var options []string
	start := g.Page * movePage
	for _, m := range moves[start:min(start+movePage, len(moves))] {
		options = append(options, m.words)
	}
	if start+movePage < len(moves) {
		options = append(options, "more moves…")
	}
	if g.Page != 0 {
		options = append(options, "first moves")
	}
	return append(options, "position", "leave game")
}

// boardMove reports whether words are a legal move on the board now, on the
// page of moves being shown or not: a piece can be pressed, or its move typed.
func (g Contest) boardMove(words string) bool {
	if !boardGame(g.Name) {
		return false
	}
	_, moves, end := g.position()
	return end == "" && slices.ContainsFunc(moves, func(m boardMove) bool { return m.words == words })
}
func (g *Contest) browse(move string) string {
	if move == "position" {
		p, _, _ := g.position()
		if g.Name == "draughts" {
			return p.describeDraughts(g.Turn)
		}
		return p.describe(g.Turn)
	}
	if move == "first moves" {
		g.Page = 0
		return "First moves."
	}
	g.Page++
	return "More moves."
}
func (b *Town) boardTurn(g *Contest, move, id string, skill int, salt uint64) string {
	_, moves, _ := g.position()
	if move == "" {
		r := seededSample(b.Seed, g.Name+"/move/"+id, salt)
		pool := len(moves)
		if int(r%100) < min(95, 22+5*b.Entities[id].Intellect+3*skill) {
			pool = min(3, pool)
		}
		move = moves[int(r/100%uint64(pool))].words
	}
	g.Moves = append(slices.Clip(g.Moves), move)
	g.Page = 0
	p, _, end := g.position()
	colors := [2]string{"White", "Black"}
	if g.Name == "draughts" {
		colors = [2]string{"Black", "White"}
	}
	line := colors[g.Turn] + ", " + move + "."
	if end != "" {
		g.Done = true
		line += " " + end
	} else if g.Name == "chess" && p.check(1-g.Turn) {
		line += " Check."
	}
	return strings.TrimSpace(line)
}
