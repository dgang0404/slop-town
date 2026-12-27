// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// GameBoard is a card game as the character sitting at it sees it, for a
// client to draw in its game window (docs/plans/pastimes.md, "The game
// window"): the seats, the character's own hand, what's face up on the
// table, and whose turn it is. It's only what the character can see: other
// hands stay hidden, except a bridge dummy once it's laid down. Someone
// watching, not playing, gets no board; the story tells them what they see.
type GameBoard struct {
	Game    string     `json:"game"`               // "poker", "euchre", "bridge", "chess", "draughts", "dominoes" or "bingo"; "sport" for a sport (sport_board.go); "job-keeping" and the like for a job's mini-game.
	Title   string     `json:"title,omitempty"`    // A sport's or a job's mini-game's window's name.
	Sport   string     `json:"sport,omitempty"`    // Which sport, for its ground.
	Seats   []GameSeat `json:"seats"`              // In seating order.
	Hand    []string   `json:"hand,omitempty"`     // The character's cards, as two-letter codes: "AS", "TD". Dominoes: the character's tiles.
	Table   []string   `json:"table,omitempty"`    // Face up for everyone: poker's shared cards, the trick being played, the domino chain.
	Dummy   []string   `json:"dummy,omitempty"`    // Bridge: the dummy's hand, once shown.
	Pot     int        `json:"pot,omitempty"`      // Poker, or the bingo pot.
	PotSaid string     `json:"pot_said,omitempty"` // The pot in the town's money: "£3.40".
	Trumps  string     `json:"trumps,omitempty"`
	Score   []int      `json:"score,omitempty"` // Euchre and bridge: each partnership's points.
	Rows    []string   `json:"rows,omitempty"`  // Chess, draughts or a bingo card, row by row.
	Called  []int      `json:"called,omitempty"`
	Moves   []string   `json:"moves,omitempty"` // Chess and draughts, on the character's turn: every move they can make, to press on the board.
	Last    string     `json:"last,omitempty"`  // Chess and draughts: the last move made.
	Job     *JobBoard  `json:"job,omitempty"`   // A job's mini-game, as pieces to draw (job_board.go).
	Over    bool       `json:"over,omitempty"`
}

// GameSeat is one seat at the table.
type GameSeat struct {
	Name string `json:"name"`
	You  bool   `json:"you,omitempty"`
	Turn bool   `json:"turn,omitempty"` // Whose turn it is.
	Out  bool   `json:"out,omitempty"`  // Folded.
}

// SeatedGame is the game the character is sitting at, as they see it, or
// nil. Looking at it changes nothing.
func (b *Town) SeatedGame(viewer string) *GameBoard {
	return b.gameBoard(viewer)
}

// gameBoard is the board for a character seated at a game, or nil.
func (b *Town) gameBoard(viewer string) *GameBoard {
	switch {
	case b.Poker != nil && b.Poker.seatOf(viewer) >= 0:
		g := b.Poker
		board := &GameBoard{Game: "poker", Table: slices.Clone(g.Board), Pot: g.Pot, PotSaid: b.potSaid(g.Pot), Over: g.Phase == "over"}
		for i, id := range g.Seats {
			board.Seats = append(board.Seats, GameSeat{Name: b.theName(id), You: id == viewer, Turn: i == g.Turn && g.Phase != "over", Out: g.Folded[i]})
		}
		if seat := g.seatOf(viewer); !g.Folded[seat] {
			board.Hand = slices.Clone(g.Hole[seat])
		}
		return board
	case b.Euchre != nil && slices.Contains(b.Euchre.Seats[:], viewer):
		g := b.Euchre
		board := &GameBoard{Game: "euchre", Trumps: g.Trump, Score: slices.Clone(g.Score[:]), Over: g.Phase == "over"}
		for i, id := range g.Seats {
			board.Seats = append(board.Seats, GameSeat{Name: b.theName(id), You: id == viewer, Turn: i == g.Turn && g.Phase != "over"})
			if id == viewer {
				board.Hand = slices.Clone(g.Hands[i])
			}
		}
		for _, p := range g.Trick {
			board.Table = append(board.Table, p.Card)
		}
		return board
	case b.Bridge != nil && slices.Contains(b.Bridge.Seats[:], viewer):
		g := b.Bridge
		board := &GameBoard{Game: "bridge", Trumps: g.Strain, Score: []int{g.Below[0] + g.Above[0], g.Below[1] + g.Above[1]}, Over: g.Phase == "over"}
		for i, id := range g.Seats {
			board.Seats = append(board.Seats, GameSeat{Name: b.theName(id), You: id == viewer, Turn: i == g.Turn && g.Phase != "over"})
			if id == viewer {
				board.Hand = slices.Clone(g.Hands[i])
			}
		}
		if g.DummyShown && g.Dummy >= 0 && g.Seats[g.Dummy] != viewer {
			board.Dummy = slices.Clone(g.Hands[g.Dummy])
		}
		for _, p := range g.Trick {
			board.Table = append(board.Table, p.Card)
		}
		return board
	case b.Dominoes != nil && !b.Dominoes.Done && b.Dominoes.seatOf(viewer) >= 0:
		g := b.Dominoes
		board := &GameBoard{Game: "dominoes", Over: g.Done}
		for i, id := range g.Players {
			board.Seats = append(board.Seats, GameSeat{Name: b.theName(id), You: id == viewer, Turn: i == g.Turn && !g.Done})
		}
		for _, d := range g.Hands[g.seatOf(viewer)] {
			board.Hand = append(board.Hand, d.word())
		}
		for _, d := range g.Chain {
			board.Table = append(board.Table, d.word())
		}
		return board
	case b.Bingo != nil && b.Bingo.Phase != "over" && b.Bingo.seatOf(viewer) >= 0:
		g := b.Bingo
		board := &GameBoard{Game: "bingo", Pot: g.Pot, PotSaid: b.potSaid(g.Pot), Called: slices.Clone(g.Called), Over: g.Phase == "over"}
		for _, s := range g.Seats {
			board.Seats = append(board.Seats, GameSeat{Name: b.theName(s.ID), You: s.ID == viewer})
		}
		seat := g.seatOf(viewer)
		board.Rows = bingoRows(g.Seats[seat], g.Called)
		return board
	}
	if g, ok := b.Contests["chess"]; ok && !g.Done && (g.Players[0] == viewer || g.Players[1] == viewer) {
		return b.boardWindow(g, viewer, "chess")
	}
	if g, ok := b.Contests["draughts"]; ok && !g.Done && (g.Players[0] == viewer || g.Players[1] == viewer) {
		return b.boardWindow(g, viewer, "draughts")
	}
	if board := b.sportWindow(viewer); board != nil {
		return board // sport_board.go
	}
	if board := b.teamWindow(viewer); board != nil {
		return board // team_board.go
	}
	return b.jobGameBoard(viewer) // job_games.go
}

func (b *Town) boardWindow(g Contest, viewer, name string) *GameBoard {
	p, moves, end := g.position()
	board := &GameBoard{Game: name, Over: end != ""}
	if n := len(g.Moves); n > 0 {
		board.Last = g.Moves[n-1]
	}
	if end == "" && g.Players[g.Turn] == viewer {
		for _, m := range moves {
			board.Moves = append(board.Moves, m.words)
		}
	}
	for i, id := range g.Players {
		board.Seats = append(board.Seats, GameSeat{Name: b.theName(id), You: id == viewer, Turn: i == g.Turn && end == ""})
	}
	for rank := 7; rank >= 0; rank-- {
		row := fmt.Sprintf("%d ", rank+1)
		for file := 0; file < 8; file++ {
			c := p.Squares[rank*8+file]
			if c == 0 {
				c = '.'
			}
			row += string(c) + " "
		}
		board.Rows = append(board.Rows, strings.TrimSpace(row))
	}
	board.Rows = append(board.Rows, "  a b c d e f g h")
	return board
}

// tableHeardLine is the play as others hear it: the move, call or claim,
// without a private hand, a bingo card, or the numbered menu.
func tableHeardLine(body string) string {
	var keep []string
	for _, line := range strings.Split(body, "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" {
			continue
		}
		if strings.HasPrefix(trim, "Your hand") || strings.HasPrefix(trim, "Your card") || strings.HasPrefix(trim, "Last call") || strings.HasPrefix(trim, "You can claim") {
			continue
		}
		if len(trim) >= 3 && trim[0] >= '1' && trim[0] <= '9' && trim[1] == '.' && trim[2] == ' ' {
			continue
		}
		keep = append(keep, trim)
	}
	return strings.Join(keep, " ")
}

func bingoRows(s BingoSeat, called []int) []string {
	var rows []string
	for r := 0; r < 3; r++ {
		var cells []string
		for c := 0; c < 9; c++ {
			if s.Grid[r][c] == 0 {
				cells = append(cells, "·")
				continue
			}
			mark := fmt.Sprintf("%d", s.Grid[r][c])
			if slices.Contains(called, s.Grid[r][c]) {
				mark = "[" + mark + "]"
			}
			cells = append(cells, mark)
		}
		rows = append(rows, strings.Join(cells, " "))
	}
	return rows
}

// potSaid is a pot in the town's money, or "" in a town without money.
func (b *Town) potSaid(n int) string {
	if !b.hasMoney() || n <= 0 {
		return ""
	}
	return b.amount(int64(n))
}
