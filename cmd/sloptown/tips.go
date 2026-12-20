// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"strings"
)

// The few words beside a choice, and the notes on the page's buttons, can be
// hidden by a player who knows the game (owner, 20 December 2026). The choice
// is the player's, kept with their settings like the font.
type tipSwitch struct{ off bool }

func (t *tipSwitch) hidden() bool { return t != nil && t.off }

// setTips answers "tips", "tips on" and "tips off".
func (s townSession) setTips(line string) string {
	if s.tips == nil {
		return "There are no tips to hide here."
	}
	if _, value, _ := strings.Cut(line, " "); value != "" {
		s.tips.off = value == "off"
		if s.web != nil {
			style := readStyle()
			style.Tips = value // Saved below, so it isn't read back yet.
			s.web.SetStyle(style)
			if s.refreshMap != nil {
				s.refreshMap()
			}
		}
		if err := saveSettings(map[string]any{"tips": value}); err != nil {
			return fmt.Sprintf("Tips are %s. It couldn't be saved for next time: %v.", value, err)
		}
	}
	if s.tips.off {
		return "Tips are hidden. Type tips on to see them again."
	}
	return "Tips are shown. Type tips off to hide them."
}

func withoutTip(label string) string {
	bare, _, _ := strings.Cut(label, noteMark)
	return bare
}

func withoutTips(choices []menuChoice) {
	for i := range choices {
		choices[i].label = withoutTip(choices[i].label)
		withoutTips(choices[i].items)
	}
}

// staying marks choices that leave the same list open when they're chosen.
func staying(choices []menuChoice) {
	for i := range choices {
		choices[i].stay = choices[i].items == nil
		staying(choices[i].items)
	}
}

// heldPrompt is what a prompt keeps from one line to the next: a line half
// typed, and the list to open again after a choice that stays.
type heldPrompt struct {
	draft []rune
	path  []string // The lists gone into, by name.
	index int
}

// reopen finds the list at path in a fresh menu, with the lists above it.
func reopen(choices []menuChoice, path []string) (up []menuLevel, found []menuChoice, ok bool) {
	for _, name := range path {
		i := -1
		for j, c := range choices {
			if c.items != nil && withoutTip(c.label) == name {
				i = j
				break
			}
		}
		if i < 0 {
			return nil, nil, false
		}
		up = append(up, menuLevel{choices, i})
		choices = insideOf(choices[i])
	}
	return up, choices, len(path) > 0
}

type menuLevel struct {
	choices []menuChoice
	index   int
}

// insideOf is an opened choice's list, with the way back at its end.
func insideOf(c menuChoice) []menuChoice {
	return append(append([]menuChoice(nil), c.items...), menuChoice{label: menuBack})
}

// barely is printed choices without their tips.
func barely(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = withoutTip(line)
	}
	return out
}
