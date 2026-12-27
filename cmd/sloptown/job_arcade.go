// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The job arcade's practice command (owner, 25 December 2026: every job
// mini-game in the game window, chosen from a list, to play them all and
// test them). "job arcade" opens the list; a number, or a number and
// easy, medium or hard, starts a game; its moves are typed or chosen as in
// work; "back" goes back to the list and "leave" closes the arcade. It takes
// no game time and nothing it does is kept (job_arcade.go in simulation).

var arcadeTiers = map[string]int{"easy": 0, "medium": 1, "hard": 2}

type jobArcade struct {
	town     *simulation.Town
	practice *simulation.JobPractice
	tier     int
	key      string // The game last started, to play again.
	round    int
	cabinet  bool // A go on the cabinet at the arcade: one game, then it closes.
	scored   bool // The cabinet's game is over and its moves were handed in.
}

// openCabinet starts a go on the arcade's job cabinet, already paid for: the
// same game window as practice, for one game, at the cabinet's own setting
// and on the board for the minute the coin went in.
func openCabinet(town *simulation.Town, out io.Writer) *jobArcade {
	p, opening, err := town.CabinetGame()
	if err != nil {
		return nil
	}
	a := &jobArcade{town: town, practice: p, cabinet: true}
	fmt.Fprintln(out, opening)
	a.show(out)
	return a
}

// cabinetMoves are the moves of the cabinet's game, once, when it's over:
// the town plays them again for the score (job_cabinet.go).
func (a *jobArcade) cabinetMoves() (string, bool) {
	if !a.cabinet || a.scored || a.practice == nil || !a.practice.Over {
		return "", false
	}
	a.scored = true
	return strings.Join(a.practice.Played, " "), true
}

func openJobArcade(town *simulation.Town, difficulty string) *jobArcade {
	tier := 1
	if t, ok := arcadeTiers[strings.ToLower(difficulty)]; ok {
		tier = t
	}
	return &jobArcade{town: town, tier: tier}
}

// list shows the games.
func (a *jobArcade) list(out io.Writer) {
	fmt.Fprintln(out, "The job arcade. Every job game with a game window, to play as practice: no time passes and nothing is kept.")
	for i, g := range a.town.JobArcadeGames() {
		fmt.Fprintf(out, "  %d. %s\n", i+1, g.Title)
	}
	fmt.Fprintln(out, "Type a number to play, or a number and easy, medium or hard (such as 3 hard). Type leave or quit to close the arcade.")
}

// handle takes a line typed in the arcade, and reports whether it closed.
func (a *jobArcade) handle(line string, out io.Writer) bool {
	switch {
	case a.cabinet && (line == "leave" || line == "back" || line == "stop" || line == "quit" || line == "exit"):
		fmt.Fprintln(out, "You step back from the cabinet.")
		return true
	}
	switch line {
	case "leave", "quit", "exit", "quit arcade", "leave arcade", "close arcade": // "quit" too (owner, 27 December 2026).
		fmt.Fprintln(out, "You leave the job arcade.")
		return true
	case "back", "list", "games":
		a.practice = nil
		a.list(out)
		return false
	}
	if a.practice == nil || a.practice.Over {
		a.start(line, out)
		return false
	}
	said := a.practice.Move(line)
	fmt.Fprintln(out, said)
	a.show(out)
	if a.practice.Over && a.cabinet {
		return true // Its score comes from the town (play.go).
	}
	if a.practice.Over {
		fmt.Fprintf(out, "That game stands for a roll of %d. Type a number for another game, back for the list, or leave.\n", a.practice.Die)
	}
	return false
}

// start begins the game a line picks.
func (a *jobArcade) start(line string, out io.Writer) {
	fields := strings.Fields(line)
	games := a.town.JobArcadeGames()
	n, err := strconv.Atoi(strings.TrimSuffix(firstOr(fields, ""), "."))
	if err != nil || n < 1 || n > len(games) {
		for i, g := range games {
			if len(fields) > 0 && fields[0] == g.Key {
				n, err = i+1, nil
			}
		}
	}
	if err != nil || n < 1 || n > len(games) {
		fmt.Fprintf(out, "Type a number from 1 to %d, or leave.\n", len(games))
		return
	}
	if len(fields) > 1 {
		if t, ok := arcadeTiers[fields[1]]; ok {
			a.tier = t
		}
	}
	a.round++
	p, opening, err := a.town.PracticeJobGame(games[n-1].Key, a.tier, a.round)
	if err != nil {
		fmt.Fprintln(out, err)
		return
	}
	a.practice, a.key = p, strconv.Itoa(n)
	fmt.Fprintf(out, "%s, on %s.\n", games[n-1].Title, []string{"easy", "medium", "hard"}[a.tier])
	fmt.Fprintln(out, opening)
	a.show(out)
}

// show draws the game window and the moves.
func (a *jobArcade) show(out io.Writer) {
	if a.practice == nil {
		return
	}
	if board := a.practice.Board(); board != nil {
		fmt.Fprintln(out, gameWindowText(*board))
	}
	if labels := a.practice.MoveLabels(); len(labels) > 0 {
		if a.cabinet {
			fmt.Fprintln(out, "Moves: "+strings.Join(labels, " · ")+" (leave or quit to step back)")
		} else {
			fmt.Fprintln(out, "Moves: "+strings.Join(labels, " · ")+" (back for the list, quit to leave the arcade)")
		}
	}
}

// board is what the page's game window shows while the arcade's open: the
// game being played, or, between games, the arcade itself, with its games
// beside it in the menu.
func (a *jobArcade) board() *simulation.GameBoard {
	if a.practice != nil {
		if board := a.practice.Board(); board != nil {
			return board
		}
	}
	return &simulation.GameBoard{Game: "job-arcade", Title: "The job arcade", Over: a.practice != nil}
}

// menu is the arcade's choices for the arrow-key menu.
func (a *jobArcade) menu() []menuChoice {
	var out []menuChoice
	if a.practice != nil && !a.practice.Over {
		labels := a.practice.MoveLabels()
		for i, move := range a.practice.Moves() {
			out = append(out, menuChoice{label: labels[i], value: move})
		}
		if a.cabinet {
			return append(out, menuChoice{label: "Step back from the cabinet", value: "leave"})
		}
		return append(out, menuChoice{label: "Back to the list of games", value: "back"}, menuChoice{label: "Leave the job arcade", value: "leave"})
	}
	if a.practice != nil && !a.cabinet {
		tier := []string{"easy", "medium", "hard"}[a.tier]
		out = append(out, menuChoice{label: "Play it again", value: a.key + " " + tier})
	}
	for i, g := range a.town.JobArcadeGames() {
		value := strconv.Itoa(i + 1)
		out = append(out, menuChoice{label: g.Title, value: value, items: []menuChoice{
			{label: "Easy", value: value + " easy"}, {label: "Medium", value: value + " medium"}, {label: "Hard", value: value + " hard"},
		}})
	}
	return append(out, menuChoice{label: "Leave the job arcade", value: "leave"})
}

func firstOr(list []string, or string) string {
	if len(list) == 0 {
		return or
	}
	return list[0]
}
