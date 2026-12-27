// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Free lines in the terminal (docs/plans/rich-talk.md, step 6). When the
// player has a free line left today, a person's menu offers “say something in
// your own words”, with the act to mark it as (or none); typed, it's
// “say to NAME: WORDS”, or “say ask to NAME: WORDS”, “say warm thank to NAME:
// WORDS”, with an act and a tone before “to”. The simulation reads it.

var errFreeLine = errors.New("Use say to NAME: YOUR WORDS, or put what it is first, as in say ask to NAME: or say warm thank to NAME:.")

// freeActLabels are the acts offered in the menu, in the owner's order.
var freeActLabels = []struct{ act, label string }{
	{"", "just say it"}, {"ask", "as a question"}, {"tell", "telling them something"}, {"thank", "thanking them"},
	{"apologise", "saying sorry"}, {"joke", "as a joke"}, {"promise", "as a promise"}, {"confide", "in confidence"},
	{"warn", "as a warning"}, {"invite", "as an invitation"}, {"agree", "agreeing"}, {"disagree", "disagreeing"},
}

// parseFreeLine reads “say [TONE] [ACT] to NAME: WORDS”.
func parseFreeLine(input string) (simulation.ActionKind, simulation.ActionArgs, error) {
	head, body, ok := strings.Cut(input, ":")
	words := strings.Fields(strings.ToLower(head))
	said := simulation.FreeWords(body)
	if !ok || len(words) < 3 || words[0] != "say" || said == "" {
		return "", simulation.ActionArgs{}, errFreeLine
	}
	to := slices.Index(words, "to")
	if to < 1 || to > 3 || to == len(words)-1 {
		return "", simulation.ActionArgs{}, errFreeLine
	}
	line := simulation.SpeechLine{Intent: simulation.FreeIntent}
	for _, w := range words[1:to] {
		switch {
		case w != "" && line.Tone == "" && line.Topic == "" && slices.Contains(simulation.FreeTones, w):
			line.Tone = w
		case w != "" && line.Topic == "" && slices.Contains(simulation.FreeActs, w):
			line.Topic = w
		default:
			return "", simulation.ActionArgs{}, errFreeLine
		}
	}
	return simulation.ActionSpeak, simulation.ActionArgs{Target: noun(words[to+1:]), Speech: line, Said: said}, nil
}

// freeLineMenu offers a free line to this person, if the player has one left.
func freeLineMenu(name string, left int) menuChoice {
	var items []menuChoice
	for _, a := range freeActLabels {
		value := "say to the " + name + ": "
		if a.act != "" {
			value = "say " + a.act + " to the " + name + ": "
		}
		items = append(items, menuChoice{label: a.label + "…", value: value, ask: "Your words, at most 280 characters. Townsfolk only catch some of it: names, thanks, and whether it's kind or cross"})
	}
	label := fmt.Sprintf("say something in your own words (%d left today)", left)
	if left == 1 {
		label = "say something in your own words (1 left today)"
	}
	return submenu(noted(label, ""), items)
}
