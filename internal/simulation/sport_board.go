// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strconv"
	"strings"
)

// Sports in the game window (owner, 24 December 2026: sports are played
// "like the card games", on a drawn pitch, court or board). Each is drawn
// from where the game stands, as whoever's playing sees it: somebody hiding
// isn't on it. The story still tells every turn in words.

// sportTitles are the windows' names.
var sportTitles = map[string]string{
	"darts": "The dartboard", "skittles": "The skittle alley", "marbles": "The marble ring", "hopscotch": "The hopscotch squares",
	"skipping": "The skipping rope", "tag": "The game of tag", "hide-and-seek": "The game of hide-and-seek", "athletics": "The running track",
	"archery": "The archery target", "hockey": "The hockey goal", "rounders": "The rounders posts", "rugby": "The rugby pitch",
	"tennis": "The tennis court", "badminton": "The badminton court", "basketball": "The basketball hoop", "volleyball": "The volleyball net", "squash": "The squash wall", "netball": "The netball ring", "baseball": "The baseball diamond", gridironName: "The American football field",
}

const (
	markYou  = "@"
	markThem = "&"
	markBall = "o"
)

// sportWindow is the drawing of the sport someone's playing, or nil.
func (b *Town) sportWindow(viewer string) *GameBoard {
	g, ok := b.Contests[b.playingSport(viewer)]
	if !ok || g.Done || boardGame(g.Name) || sportTitles[g.Name] == "" {
		return nil
	}
	me := 0
	if g.Players[1] == viewer {
		me = 1
	}
	board := &GameBoard{Game: "sport", Sport: g.Name, Title: sportTitles[g.Name]}
	for i, id := range g.Players {
		if id != "" {
			board.Seats = append(board.Seats, GameSeat{Name: b.theName(id), You: id == viewer, Turn: i == g.Turn})
		}
	}
	marks := [2]string{markYou, markThem}
	if me == 1 {
		marks = [2]string{markThem, markYou}
	}
	score := func(of func(int) string) {
		if g.Players[1] == "" {
			board.Rows = append(board.Rows, "Score: "+of(g.Score[0]))
			return
		}
		board.Rows = append(board.Rows, "Score: "+of(g.Score[me])+" to "+of(g.Score[1-me]))
	}
	plain := strconv.Itoa
	side := g.Round % 2 // Whose go it is, where the sides swap.
	switch g.Name {
	case "tennis", "badminton", "basketball", "volleyball", "squash", "netball":
		board.Rows = g.courtRows(marks)
		score(plain)
		board.Rows = append(board.Rows, fmt.Sprintf("First to %d", g.Goal))
	case "baseball":
		board.Rows = g.baseballRows(marks)
		score(plain)
	case gridironName:
		board.Rows = g.gridironRows(marks)
		score(plain)
	case "darts":
		board.Rows = []string{". . 5 20 1 . .", ". 12 . . . 18 .", "9 . . o . . 4", ". 14 . . . 13 .", ". . 7 3 2 . ."}
		left := "Left to score: " + plain(g.Score[me])
		if g.Players[1] != "" {
			left += " · theirs " + plain(g.Score[1-me])
		}
		board.Rows = append(board.Rows, left)
	case "skittles":
		board.Rows = []string{". . ! . .", ". ! . ! .", "! . ! . !", ". ! . ! .", ". . ! . .", ". . " + markBall + " . ."}
		score(plain)
		hand := g.Round/2 + 1
		if g.Players[1] == "" {
			hand = g.Round + 1
		}
		board.Rows = append(board.Rows, fmt.Sprintf("Hand %d of %d", hand, skittleHands))
	case "marbles":
		left := 13 - g.Score[0] - g.Score[1]
		var cells []string
		for i := range 13 {
			if i < left {
				cells = append(cells, markBall)
			} else {
				cells = append(cells, ".")
			}
		}
		for at, n := range []int{3, 7, 3} {
			from := []int{0, 3, 10}[at]
			pad := strings.Repeat(". ", (9-n)/2)
			board.Rows = append(board.Rows, strings.TrimSpace(pad+strings.Join(cells[from:from+n], " ")+" "+pad))
		}
		board.Rows = append(board.Rows, fmt.Sprintf("In the ring: %d", left))
		score(plain)
	case "hopscotch":
		for i, mark := range marks {
			var row []string
			for n := 1; n <= g.Goal; n++ {
				if n == g.Score[i]+1 {
					row = append(row, "["+plain(n)+"]")
				} else {
					row = append(row, plain(n))
				}
			}
			board.Rows = append(board.Rows, mark+" "+strings.Join(row, " "))
		}
		board.Rows = append(board.Rows, "In brackets: the square to aim for")
	case "skipping":
		score(plain)
		board.Rows = append(board.Rows, fmt.Sprintf("Go %d of 3 · jumps, best go", g.Round/2+1))
	case "hide-and-seek":
		if side == me {
			board.Rows = []string{"[base] . . . . . . " + markYou, "You're the one hiding."}
		} else {
			board.Rows = []string{"[base] " + markYou + " . . ? . . ?", "They're hiding somewhere."}
		}
		score(plain)
		board.Rows = append(board.Rows, fmt.Sprintf("Go %d of 6", g.Round+1))
	case "tag":
		board.Rows = []string{". . . . . . .", ". " + marks[g.Score[0]] + " . . . " + marks[1-g.Score[0]] + " .", ". . . . . . ."}
		it := "You're it."
		if g.Score[0] != me {
			it = "They're it."
		}
		board.Rows = append(board.Rows, it, fmt.Sprintf("Turns to the whistle: %d", g.Score[1]-g.Round))
	case "athletics":
		event, turn, of := "A hundred metres", 1, 1
		switch {
		case g.Round >= 4:
			event, turn, of = "Putting the shot", g.Round-3, 3
		case g.Round >= 1:
			event, turn, of = "Long jump", g.Round, 3
		}
		board.Rows = []string{fmt.Sprintf("%s, go %d of %d", event, turn, of)}
		if g.Round == 0 {
			board.Rows = append(board.Rows, markYou+" = = = = = = = = |")
			if g.Players[1] != "" {
				board.Rows = append(board.Rows, markThem+" = = = = = = = = |")
			}
		} else if g.Best != [2]int{} {
			best := fmt.Sprintf("Best so far: %.2f metres", float64(g.Best[me])/100)
			if g.Players[1] != "" {
				best += fmt.Sprintf(" · theirs %.2f", float64(g.Best[1-me])/100)
			}
			board.Rows = append(board.Rows, best)
		}
		if g.Players[1] != "" {
			board.Rows = append(board.Rows, fmt.Sprintf("Events won: %d to %d", g.Score[me], g.Score[1-me]))
		}
	case "archery":
		board.Rows = []string{"1 1 1 1 1 1 1", "1 4 4 4 4 4 1", "1 4 7 7 7 4 1", "1 4 7 10 7 4 1", "1 4 7 7 7 4 1", "1 4 4 4 4 4 1", "1 1 1 1 1 1 1"}
		score(plain)
		shot := g.Round + 1
		if g.Players[1] != "" {
			shot = g.Round/2 + 1
		}
		board.Rows = append(board.Rows, fmt.Sprintf("Arrow %d of %d", shot, g.Goal))
	case "hockey":
		board.Rows = []string{"| = = = = = |", "| . . " + marks[1-side] + " . . |", ". . . . . . .", ". . . " + markBall + " . . .", ". . . " + marks[side] + " . . ."}
		score(plain)
		board.Rows = append(board.Rows, fmt.Sprintf("Shot %d of %d", g.Round/2+1, g.Goal))
	case "rounders":
		board.Rows = []string{". . . 2 . . .", ". 3 . " + marks[1-side] + " . 1 .", ". . . " + markBall + " . . .", ". 4 . " + marks[side] + " . . ."}
		score(func(n int) string { return strconv.FormatFloat(float64(n)/2, 'f', -1, 64) })
		board.Rows = append(board.Rows, fmt.Sprintf("Ball %d of %d", g.Round/2+1, g.Goal))
	case "rugby":
		s := g.Rugby
		run := s.Completed % 2
		at := s.Metres * 9 / 30
		var line []string
		for i := range 10 {
			switch {
			case i == at:
				line = append(line, marks[run]+markBall)
			case i == at+1:
				line = append(line, marks[1-run])
			default:
				line = append(line, ".")
			}
		}
		board.Rows = []string{". . . . . . . . . . | try", strings.Join(line, " ") + " | line", ". . . . . . . . . . |",
			fmt.Sprintf("%d metres to go · touch %d of 6", 30-s.Metres, s.Touches+1)}
		score(plain)
		board.Rows = append(board.Rows, fmt.Sprintf("Attack %d of 4", s.Completed+1))
	}
	if g.Players[1] != "" && strings.Contains(strings.Join(board.Rows, " "), markThem) {
		board.Rows = append(board.Rows, markYou+" you · "+markThem+" "+b.theName(g.Players[1-me]))
	}
	return board
}
