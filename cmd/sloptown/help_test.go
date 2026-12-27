// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Every subject in the list opens, takes no time, and help all has them all.
func TestHelpBySubject(t *testing.T) {
	list, all := helpTopics(), ""
	if a, ok := helpAnswer("help all"); ok {
		all = a
	}
	for _, h := range helpSubjects {
		answer, ok := helpAnswer("help " + h.key)
		if !ok || !strings.Contains(list, "“help "+h.key+"”") || !strings.Contains(all, answer) || !freeAction("help "+h.key) {
			t.Error(h.key, answer)
		}
		for _, l := range h.lines {
			if !strings.Contains(answer, l) {
				t.Error(h.key, "leaves out", l)
			}
		}
	}
	if got, ok := helpAnswer("help nonsense"); !ok || got != list {
		t.Error(got)
	}
	if _, ok := helpAnswer("helpful"); ok {
		t.Error("helpful isn't a question")
	}
}

// Entering a place by its name is the same walk as going into it: the menu
// offers “enter the tailor shop”, which used to answer “Use enter the
// workplace.”
func TestEnterAPlaceByName(t *testing.T) {
	for _, line := range []string{"enter the tailor shop", "enter tailor shop", "go in the tailor shop"} {
		action, args, err := parseTownAction(strings.Fields(line))
		if err != nil || action != simulation.ActionGoInto || args.Target != "town/tailor-shop" {
			t.Error(line, action, args, err)
		}
	}
	if action, _, err := parseTownAction([]string{"enter", "my", "house"}); err != nil || action != simulation.ActionGoHome {
		t.Error(action, err)
	}
}

// People ask how to play a game by its own name.
func TestHowToPlayAGameByName(t *testing.T) {
	want, _ := howToAnswer("how to play games")
	for _, line := range []string{"how to play cards", "how to play poker", "how to play a game of chess", "play cards"} {
		if got, ok := howToAnswer(line); !ok || got != want {
			t.Error(line, got)
		}
	}
}

// “Go to” a place by name goes in, as entering it does.
func TestGoToAPlaceByName(t *testing.T) {
	action, args, err := parseTownAction(strings.Fields("go to the toy store"))
	same, sameArgs, _ := enterPlace("toy store")
	if err != nil || action != simulation.ActionGoInto || action != same || args != sameArgs {
		t.Errorf("%q %+v, %v", action, args, err)
	}
	if _, _, err := parseTownAction(strings.Fields("go sideways")); err == nil {
		t.Error("went sideways")
	}
	if got := listWords([]string{"mill", "allotments"}); got != "a mill and allotments" {
		t.Error(got)
	}
}
