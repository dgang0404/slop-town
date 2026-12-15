// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// The game window's board shows a seated player their own cards and what's
// face up, never another player's hand, and nothing to someone not seated
// (game_board.go).
func TestGameBoardShowsOnlyWhatTheCharacterSees(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	other := b.sortedActors()[0]
	if other == player {
		other = b.sortedActors()[1]
	}
	b.Poker = &HoldemTable{Seats: []string{player, other}, Hole: [][]string{{"AS", "KD"}, {"2C", "3C"}},
		Folded: []bool{false, false}, Board: []string{"9H", "9S", "4D"}, Pot: 4, Phase: "bet", Turn: 1}
	board := b.gameBoard(player)
	if board == nil || board.Game != "poker" || !slices.Equal(board.Hand, []string{"AS", "KD"}) || len(board.Table) != 3 || board.Pot != 4 {
		t.Fatal(board)
	}
	if !board.Seats[0].You || board.Seats[0].Turn || !board.Seats[1].Turn || board.Seats[1].Name == "" {
		t.Fatal(board.Seats)
	}
	if theirs := b.gameBoard(other); theirs == nil || slices.Contains(theirs.Hand, "AS") || !slices.Equal(theirs.Hand, []string{"2C", "3C"}) {
		t.Fatal("someone else's board shows the wrong hand:", theirs)
	}
	b.Poker.Folded[0] = true
	if board := b.gameBoard(player); len(board.Hand) != 0 || !board.Seats[0].Out {
		t.Fatal("a folded hand is still shown:", board)
	}
	b.Poker = &HoldemTable{Seats: []string{other}, Hole: [][]string{{"2C", "3C"}}, Folded: []bool{false}}
	if board := b.gameBoard(player); board != nil {
		t.Fatal("a watcher got a board:", board)
	}
}
