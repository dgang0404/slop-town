// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A team match is drawn for whoever's in it, from their side of it: the same
// ball, the score their way round, and one of them marked as themselves.
func TestTeamMatchesHaveTheirWindow(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	var ids []string
	for _, id := range b.Residents() {
		if b.isTownsfolk(id) && len(ids) < 5 {
			ids = append(ids, id)
		}
	}
	me, mate, foe, foe2, other := player, ids[0], ids[1], ids[2], ids[3]
	sides := [2][]string{{foe, foe2}, {me, mate}}
	see := func(viewer string) string {
		board := b.teamWindow(viewer)
		if board == nil || board.Game != "sport" || board.Title == "" || len(board.Seats) != 4 {
			t.Fatal("no window for", viewer, board)
		}
		text := strings.Join(board.Rows, "\n")
		t.Log(board.Title + "\n" + text)
		if field := strings.Join(board.Rows[:len(board.Rows)-1], "\n"); strings.Count(field, markYou) != 1 || strings.Count(field, markMate) != 1 || strings.Count(field, markThem) != 2 {
			t.Error("not everyone's drawn once")
		}
		return text
	}

	b.Football = &Kickabout{Phase: "play", Sides: sides, Ball: mate, Goals: [2]int{3, 1}}
	if text := see(me); !strings.Contains(text, markMate+" "+markBall) || !strings.Contains(text, "Score: 1 to 3") {
		t.Error("the player's side of it is wrong")
	}
	if text := see(foe); !strings.Contains(text, markThem+" "+markBall) || !strings.Contains(text, "Score: 3 to 1") {
		t.Error("the other side of it is wrong")
	}
	if b.gameBoard(me) == nil || b.teamWindow(other) != nil {
		t.Error("the wrong people see it")
	}
	b.Football.Phase = "ask"
	if b.teamWindow(me) != nil {
		t.Error("drawn before it's begun")
	}
	b.Football = nil

	b.Cricket = &CricketMatch{Phase: "play", Sides: sides, Striker: me, Bowler: foe, Left: 5, Runs: [2]int{12, 4}, Wickets: [2]int{1, 0}}
	// Whoever's waiting to bat isn't on the grass.
	board := b.teamWindow(me)
	text := strings.Join(board.Rows, "\n")
	t.Log(board.Title + "\n" + text)
	if !strings.Contains(text, markBall+" "+markThem) || !strings.Contains(text, "Score: 4 for 0 · theirs 12 for 1") || !strings.Contains(text, "Balls left: 5") {
		t.Error("the cricket's wrong")
	}
	if b.teamWindow(mate) == nil || b.teamWindow(other) != nil {
		t.Error("the wrong people see the cricket")
	}
}
