// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The game window (docs/plans/pastimes.md, "The game window"). While the
// player sits at a card game, a framed board follows each turn: the seats,
// whose turn it is, their own hand and what's face up. It isn't there when
// no game is on. It opens with one line a screen reader hears and, in a
// real terminal with animations on, draws itself in a line at a time; it
// closes with one line too. The story still tells every move in words, so
// the window only adds to it. A character playing by roll gets no window.

const gameWindowWidth = 46

// gameWindowFrame is how long each line of the opening takes to appear.
const gameWindowFrame = 25 * time.Millisecond

// gameWindowTitles names each game's window for the line that opens it.
var gameWindowTitles = map[string]string{"poker": "The poker table", "euchre": "The euchre table", "bridge": "The bridge table", "chess": "The chess board", "draughts": "The draughts board", "dominoes": "The dominoes table", "bingo": "The bingo card"}

// cardGames are the games with a game window and "let my character play".
var cardGames = []simulation.ActionKind{simulation.ActionPoker, simulation.ActionCards, simulation.ActionBridge, simulation.ActionDominoes, simulation.ActionBingo}

// autoplayCommand turns a move in a card game into "let my character play"
// while autoplay is on (autoplay on / autoplay off).
func (s townSession) autoplayCommand(cmd *townCommand) {
	if s.narrator == nil || !s.narrator.autoplay || !slices.Contains(cardGames, cmd.Action) || s.observe == nil {
		return
	}
	if scene, err := s.observe(); err == nil && scene.Game != nil && !scene.Game.Over {
		cmd.Args.Body = "auto"
	}
}

// autoplayStarted reports a game just begun while autoplay is on, so the
// character plays its first hand at once.
func (s townSession) autoplayStarted(cmd townCommand) bool {
	if s.narrator == nil || !s.narrator.autoplay || !slices.Contains(cardGames, cmd.Action) || cmd.Args.Body != "" || s.observe == nil {
		return false
	}
	scene, err := s.observe()
	return err == nil && scene.Game != nil && !scene.Game.Over
}

// showGameWindow draws the board after a turn, if it changed, and says when
// the window opens or closes. While the character plays for the player
// there's no window: it's them at the table, told in words.
func (s townSession) showGameWindow(out io.Writer, auto bool) {
	n := s.narrator
	if n == nil || s.observe == nil {
		return
	}
	scene, err := s.observe()
	if err != nil {
		return
	}
	if scene.Game == nil || auto || n.autoplay {
		if n.gameShown != "" {
			fmt.Fprintln(out, "The game window closes.")
			n.gameShown = ""
		}
		return
	}
	board := gameWindowText(*scene.Game)
	if board == n.gameShown {
		return
	}
	opening := n.gameShown == ""
	n.gameShown = board
	if opening {
		if scene.Game.Job != nil {
			fmt.Fprintln(out, "Work game — "+gameWindowName(*scene.Game))
		} else {
			fmt.Fprintln(out, gameWindowName(*scene.Game)+" opens.")
		}
	}
	if !opening || !n.animate {
		fmt.Fprintln(out, board)
		return
	}
	for _, line := range strings.Split(board, "\n") { // Drawn in, a line at a time.
		fmt.Fprintln(out, line)
		time.Sleep(gameWindowFrame)
	}
}

// gameWindowName is the window's name: a card game's own, or a job's
// mini-game's, in the job's words (job_games.go).
func gameWindowName(g simulation.GameBoard) string {
	if g.Title != "" {
		return g.Title
	}
	return gameWindowTitles[g.Game]
}

// gameWindowText frames the board in box characters.
func gameWindowText(g simulation.GameBoard) string {
	title := strings.TrimPrefix(gameWindowName(g), "The ")
	if title != "" {
		title = strings.ToUpper(title[:1]) + title[1:]
	}
	var rows []string
	var seats []string
	for _, seat := range g.Seats {
		name := seat.Name
		if seat.You {
			name = "you"
		}
		switch {
		case seat.Out:
			name += " (out)"
		case seat.Turn:
			name = "▸ " + name
		}
		seats = append(seats, name)
	}
	if len(seats) > 0 { // A job's mini-game has no seats.
		rows = append(rows, wrapRow("Seats: ", strings.Join(seats, " · "))...)
	}
	if len(g.Hand) > 0 {
		if g.Game == "dominoes" {
			rows = append(rows, wrapRow("Your hand: ", strings.Join(g.Hand, " "))...)
		} else {
			rows = append(rows, wrapRow("Your hand: ", cardFaces(g.Hand))...)
		}
	}
	for _, row := range g.Rows {
		rows = append(rows, wrapRow("", row)...)
	}
	if len(g.Called) > 0 {
		var calls []string
		for _, n := range g.Called {
			calls = append(calls, fmt.Sprint(n))
		}
		rows = append(rows, wrapRow("Called: ", strings.Join(calls, " "))...)
	}
	if len(g.Dummy) > 0 {
		rows = append(rows, wrapRow("Dummy: ", cardFaces(g.Dummy))...)
	}
	if len(g.Table) > 0 {
		if g.Game == "dominoes" {
			rows = append(rows, wrapRow("On the table: ", strings.Join(g.Table, " "))...)
		} else {
			rows = append(rows, wrapRow("On the table: ", cardFaces(g.Table))...)
		}
	}
	var extra []string
	if g.Trumps != "" {
		extra = append(extra, "trumps "+suitFace(g.Trumps))
	}
	if g.PotSaid != "" {
		extra = append(extra, "pot "+g.PotSaid)
	} else if g.Pot > 0 {
		extra = append(extra, fmt.Sprint("pot ", g.Pot))
	}
	if len(g.Score) == 2 {
		extra = append(extra, fmt.Sprintf("score %d to %d", g.Score[0], g.Score[1]))
	}
	if g.Over {
		extra = append(extra, "the hand is over")
	}
	if len(extra) > 0 {
		rows = append(rows, wrapRow("", strings.Join(extra, " · "))...)
	}
	inner := gameWindowWidth - 4
	top := "┌─ " + title + " " + strings.Repeat("─", max(1, gameWindowWidth-5-utf8.RuneCountInString(title))) + "┐"
	lines := []string{top}
	for _, row := range rows {
		lines = append(lines, "│ "+row+strings.Repeat(" ", max(0, inner-utf8.RuneCountInString(row)))+" │")
	}
	lines = append(lines, "└"+strings.Repeat("─", gameWindowWidth-2)+"┘")
	return strings.Join(lines, "\n")
}

// wrapRow fits a labelled row inside the window, wrapping at spaces.
func wrapRow(label, text string) []string {
	inner := gameWindowWidth - 4
	var rows []string
	line := label
	indent := strings.Repeat(" ", utf8.RuneCountInString(label))
	for _, word := range strings.Fields(text) {
		if utf8.RuneCountInString(line)+utf8.RuneCountInString(word)+1 > inner && strings.TrimSpace(line) != "" {
			rows = append(rows, strings.TrimRight(line, " "))
			line = indent
		}
		if strings.TrimSpace(line) != "" && !strings.HasSuffix(line, " ") {
			line += " "
		}
		line += word
	}
	return append(rows, line)
}

// cardFaces writes cards as rank and suit symbol: "A♠ 10♦".
func cardFaces(cards []string) string {
	faces := make([]string, 0, len(cards))
	for _, c := range cards {
		if len(c) != 2 {
			faces = append(faces, c)
			continue
		}
		rank := string(c[0])
		if rank == "T" {
			rank = "10"
		}
		faces = append(faces, rank+suitFace(string(c[1])))
	}
	return strings.Join(faces, " ")
}

func suitFace(suit string) string {
	switch suit {
	case "C":
		return "♣"
	case "D":
		return "♦"
	case "H":
		return "♥"
	case "S":
		return "♠"
	case "N", "NT":
		return "no trumps"
	}
	return suit
}
