// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Every sport has its window, drawn from the game as it stands at every
// turn, for whoever's playing and nobody else.
func TestEverySportHasItsWindow(t *testing.T) {
	t.Parallel()
	for _, name := range sportNames {
		if !boardGame(name) && sportTitles[name] == "" {
			t.Error("no window for", name)
		}
	}
	// The drawing takes only the game's own position, so one town does for all.
	b, _ := sportPair(t, "hockey")
	me, other := b.playerID(), b.GivenID("partner")
	for _, name := range sportNames {
		if boardGame(name) {
			continue
		}
		g, _ := b.startContest(me, other, name, b.now)
		b.Contests = nil
		seen := map[string]bool{}
		for turns := 0; !g.Done && turns < 400; turns++ {
			b.Contests = map[string]Contest{name: g}
			board := b.gameBoard(me)
			if board == nil || board.Game != "sport" || len(board.Seats) != 2 || !board.Seats[0].You || len(board.Rows) < 2 {
				t.Fatal(name, board)
			}
			text := strings.Join(board.Rows, "\n")
			for _, row := range board.Rows {
				if len([]rune(row)) > 60 || strings.Contains(row, "-1") || strings.Contains(row, "%!") {
					t.Fatal(name, row)
				}
			}
			if seen[text] = true; turns == 0 {
				t.Log(name + "\n" + text)
			}
			b.playContest(&g, "")
		}
		if !g.Done || len(seen) < 2 {
			t.Error(name, "looks the same all through", len(seen), g.Done)
		}
		if b.gameBoard(b.TownsfolkID(1)) != nil && b.TownsfolkID(1) != other {
			t.Error(name, "drawn for somebody who isn't playing")
		}
	}
}
