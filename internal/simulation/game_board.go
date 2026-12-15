// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "slices"

// GameBoard is a card game as the character sitting at it sees it, for a
// client to draw in its game window (docs/plans/pastimes.md, "The game
// window"): the seats, the character's own hand, what's face up on the
// table, and whose turn it is. It's only what the character can see: other
// hands stay hidden, except a bridge dummy once it's laid down. Someone
// watching, not playing, gets no board; the story tells them what they see.
type GameBoard struct {
	Game   string     `json:"game"`            // "poker", "euchre" or "bridge".
	Seats  []GameSeat `json:"seats"`           // In seating order.
	Hand   []string   `json:"hand,omitempty"`  // The character's cards, as two-letter codes: "AS", "TD".
	Table  []string   `json:"table,omitempty"` // Face up for everyone: poker's shared cards, the trick being played.
	Dummy  []string   `json:"dummy,omitempty"` // Bridge: the dummy's hand, once shown.
	Pot    int        `json:"pot,omitempty"`   // Poker.
	Trumps string     `json:"trumps,omitempty"`
	Score  []int      `json:"score,omitempty"` // Euchre and bridge: each partnership's points.
	Over   bool       `json:"over,omitempty"`
}

// GameSeat is one seat at the table.
type GameSeat struct {
	Name string `json:"name"`
	You  bool   `json:"you,omitempty"`
	Turn bool   `json:"turn,omitempty"` // Whose turn it is.
	Out  bool   `json:"out,omitempty"`  // Folded.
}

// gameBoard is the board for a character seated at a game, or nil.
func (b *Town) gameBoard(viewer string) *GameBoard {
	switch {
	case b.Poker != nil && b.Poker.seatOf(viewer) >= 0:
		g := b.Poker
		board := &GameBoard{Game: "poker", Table: slices.Clone(g.Board), Pot: g.Pot, Over: g.Phase == "over"}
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
	}
	return nil
}
