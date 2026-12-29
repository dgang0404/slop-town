// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// How long a year is, and the time of year the town starts at
// (docs/plans/town-calendar.md; owner, 14, 16 and 28 December 2026): 365 days
// "like normal" unless the player picks a shorter one, for a town where the
// seasons go by sooner.

const usualYear = "365 days, as in life"

// yearLengths are the shorter years: what they're typed as, what they say,
// and the days in a season.
var yearLengths = []struct {
	word, label string
	season      int
}{
	{"month", "120 days: a month to each season", 30},
	{"fortnight", "56 days: a fortnight to each season", 14},
	{"week", "28 days: a week to each season", 7},
}

// seasonDays is how long a season is in the year picked.
func seasonDays(year string) int {
	for _, y := range yearLengths {
		if y.word == year {
			return y.season
		}
	}
	return simulation.RealSeason
}

func yearWords() (words []string) {
	for _, y := range yearLengths {
		words = append(words, y.word)
	}
	return words
}

func startWords() []string { return append(simulation.Seasons()[1:], simulation.AnySeason) }

func yearChoice() newGameChoice {
	c := newGameChoice{word: "year", title: "How long a year is", usual: usualYear,
		explain: "In a shorter year the seasons, the crops and people's birthdays come round sooner, and everyone ages sooner too. It has four months: April, July, October and January."}
	for _, y := range yearLengths {
		c.options = append(c.options, newGameOption{y.label, y.word})
	}
	c.now = func(p *newGamePicks) string { return p.year }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !slices.Contains(yearWords(), v) {
			return errChooseFromList
		}
		p.year = v
		return nil
	}
	return c
}

func startsChoice() newGameChoice {
	c := newGameChoice{word: "starts", title: "Time of year it starts", usual: "spring",
		explain: "The season on your first day: the weather, what's growing, the bugs about and how early it gets dark."}
	for _, s := range startWords() {
		label := s
		if s == simulation.AnySeason {
			label = "let the seed choose"
		}
		c.options = append(c.options, newGameOption{label, s})
	}
	c.now = func(p *newGamePicks) string { return p.starts }
	c.set = func(p *newGamePicks, v string) error {
		if v != "" && !slices.Contains(startWords(), v) {
			return errChooseFromList
		}
		p.starts = v
		return nil
	}
	return c
}
