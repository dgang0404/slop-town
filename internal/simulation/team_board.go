// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Team football and cricket in the game window (sport_board.go), for whoever
// is playing. A match keeps who's on which side and who has the ball or the
// bat, and not where on the grass each one stands, so that's all that's drawn:
// each side in its own half, or the two at the wickets and the rest around.
const (
	markMate = "+"
	matesFit = 3 // Across a row.
)

// teamWindow is the drawing of the team match someone's in, or nil.
func (b *Town) teamWindow(viewer string) *GameBoard {
	if g := teamOf(viewer, b.Football, b.OtherFootball); g != nil && g.Phase == "play" {
		side := g.sideOf(viewer)
		board := b.teamSeats("football", "The football pitch", viewer, g.Sides, g.Ball)
		board.Rows = append(board.Rows, ". . . [ ] . . .")
		board.Rows = append(board.Rows, teamRows(g.Sides[1-side], viewer, g.Ball, markThem)...)
		board.Rows = append(board.Rows, "- - - - - - - -")
		board.Rows = append(board.Rows, teamRows(g.Sides[side], viewer, g.Ball, markMate)...)
		board.Rows = append(board.Rows, ". . . [ ] . . .", fmt.Sprintf("Score: %d to %d", g.Goals[side], g.Goals[1-side]), teamKey)
		return board
	}
	if g := teamOf(viewer, b.Cricket, b.OtherCricket); g != nil && g.Phase == "play" && g.Striker != "" && g.Bowler != "" {
		side := g.sideOf(viewer)
		mark := func(id string) string {
			switch {
			case id == viewer:
				return markYou
			case g.sideOf(id) == side:
				return markMate
			}
			return markThem
		}
		field := []string{".", ".", ".", "."} // Whoever's side is bowling, round about.
		at := 0
		for _, id := range g.Sides[1-max(0, g.sideOf(g.Striker))] {
			if id != g.Bowler && at < len(field) {
				field[at] = mark(id)
				at++
			}
		}
		board := b.teamSeats("cricket", "The cricket pitch", viewer, g.Sides, g.Striker)
		board.Rows = []string{
			". . . ! . . .",
			". " + field[0] + " . " + mark(g.Striker) + " . " + field[1] + " .",
			". . . | . . .",
			". " + field[2] + " . | . " + field[3] + " .",
			". . " + markBall + " " + mark(g.Bowler) + " . . .",
			". . . ! . . .",
			fmt.Sprintf("Score: %d for %d · theirs %d for %d", g.Runs[side], g.Wickets[side], g.Runs[1-side], g.Wickets[1-side]),
			fmt.Sprintf("Balls left: %d", g.Left), teamKey}
		return board
	}
	return nil
}

var teamKey = markYou + " you · " + markMate + " your side · " + markThem + " theirs · " + markBall + " the ball"

func (b *Town) teamSeats(sport, title, viewer string, sides [2][]string, has string) *GameBoard {
	board := &GameBoard{Game: "sport", Sport: sport, Title: title}
	for _, id := range slices.Concat(sides[0], sides[1]) {
		board.Seats = append(board.Seats, GameSeat{Name: b.theName(id), You: id == viewer, Turn: id == has})
	}
	return board
}

// teamRows is one side spread over its half, the ball beside whoever has it.
func teamRows(side []string, viewer, ball, mark string) []string {
	var rows []string
	for part := range slices.Chunk(side, matesFit) {
		cells := []string{".", ".", ".", ".", ".", ".", ".", "."}
		for i, id := range part {
			at := 1 + i*2
			if cells[at] = mark; id == viewer {
				cells[at] = markYou
			}
			if id == ball {
				cells[at+1] = markBall
			}
		}
		rows = append(rows, strings.Join(cells, " "))
	}
	return rows
}
