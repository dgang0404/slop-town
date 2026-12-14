// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The game window frames the board: whose turn, the player's own hand and
// the cards face up, every line the same width (game_window.go).
func TestGameWindowText(t *testing.T) {
	text := gameWindowText(simulation.GameBoard{Game: "poker", Pot: 6, Hand: []string{"AS", "TD"}, Table: []string{"9H"},
		Seats: []simulation.GameSeat{{Name: "Mei Lopez", Turn: true}, {Name: "you", You: true}, {Name: "the clerk", Out: true}}})
	for _, want := range []string{"Poker table", "▸ Mei Lopez", "you", "the clerk (out)", "Your hand: A♠ 10♦", "On the table: 9♥", "pot 6"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in\n%s", want, text)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if utf8.RuneCountInString(line) != gameWindowWidth {
			t.Fatalf("line %q is %d wide, not %d", line, utf8.RuneCountInString(line), gameWindowWidth)
		}
	}
}
