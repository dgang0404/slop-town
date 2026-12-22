// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/storage"
	"github.com/dgang0404/slop-town/internal/view"
)

// Everyone's own figure on the map (owner, 22 December 2026; tile-view.md):
// each person is drawn as a figure picked by the seed, and the player can
// choose theirs in the new-game menu or with “figure”. The choice is the
// save's own (storage's view settings), never the town's.

const figureWord = "figure"

// figure is the player's chosen figure, from 1, or 0 for the seed's.
func (s *townSession) figure() int {
	if s.figurePick != "" && s.savePath != "" {
		if _, err := os.Stat(s.savePath); err == nil && storage.SetViewSetting(s.savePath, figureWord, s.figurePick) == nil {
			s.figurePick = "" // The new game's pick, kept once the save is there.
		}
	}
	value := s.figurePick
	if value == "" && s.savePath != "" {
		value, _ = storage.ViewSetting(s.savePath, figureWord)
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 || n > view.FigureCount() {
		return 0
	}
	return n
}

// setFigure answers “figure”, “figure 7” and “figure seed”.
func (s *townSession) setFigure(line string) string {
	count := view.FigureCount()
	value := strings.TrimSpace(strings.TrimPrefix(line, figureWord))
	how := fmt.Sprintf("Type “figure 1” to “figure %d” to choose another, or “figure seed” for the seed's.", count)
	if value == "" {
		if n := s.figure(); n > 0 {
			return fmt.Sprintf("You're figure %d of %d on the map. %s", n, count, how)
		}
		return "Your figure on the map is the seed's choice. " + how
	}
	if value == "seed" {
		value = ""
	} else if n, err := strconv.Atoi(value); err != nil || n < 1 || n > count {
		return fmt.Sprintf("A figure is a number from 1 to %d, or “seed”.", count)
	}
	if s.savePath == "" {
		s.figurePick = value
	} else if err := storage.SetViewSetting(s.savePath, figureWord, value); err != nil {
		return fmt.Sprintf("Your figure couldn't be saved: %v.", err)
	}
	if s.refreshMap != nil {
		s.refreshMap()
	}
	if value == "" {
		return "Your figure on the map is the seed's choice again."
	}
	return fmt.Sprintf("You're figure %s on the map now.", value)
}

// figureMenu is the setting's place in Settings.
func figureMenu() menuChoice {
	return explained("Your figure on the map…", figureWord, fmt.Sprintf("which of the %d figures is you", view.FigureCount()))
}

// figureChoice is the new-game menu's line for the player's figure: the page
// shows the figures; the terminal names them by number.
func figureChoice() newGameChoice {
	var options []newGameOption
	for n := 1; n <= view.FigureCount(); n++ {
		options = append(options, newGameOption{fmt.Sprintf("figure %d", n), strconv.Itoa(n)})
	}
	return newGameChoice{word: figureWord, title: "Your figure on the map", options: options,
		explain: "Which figure is you on the map. Everyone else's is picked by the seed; you can change yours later with “figure”.",
		now:     func(p *newGamePicks) string { return p.figure },
		set: func(p *newGamePicks, v string) error {
			if n, err := strconv.Atoi(v); v != "" && (err != nil || n < 1 || n > view.FigureCount()) {
				return fmt.Errorf("A figure is a number from 1 to %d.", view.FigureCount())
			}
			p.figure = v
			return nil
		}}
}
