// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A game takes one word of each kind; it reads as the command it means, the
// other words don't, and a greeting or question without a name asks for one.
func TestOneWordOfEachKind(t *testing.T) {
	w := gameWords{Wait: "chill", Greet: "howdy", News: "what's good"}
	for typed, want := range map[string]string{
		"chill":                           "wait",
		"chill 30":                        "wait 30",
		"chill for an hour":               "wait an hour",
		"howdy the porter":                "introduce yourself to the porter",
		"howdy, baker!":                   "introduce yourself to baker",
		"what's good, porter?":            "ask porter what they've seen",
		"ask the clerk what's good?":      "ask the clerk what they've seen",
		"hang out":                        "hang out", // Another game's word.
		"hi porter":                       "hi porter",
		"what's up, porter?":              "what's up, porter?",
		"wait":                            "wait",
		"ask the porter for their number": "ask the porter for their number",
	} {
		if got, hint := w.inOtherWords(typed); got != want || hint != "" {
			t.Fatalf("%q read as %q (%q), not %q", typed, got, hint, want)
		}
	}
	for _, bare := range []string{"howdy", "what's good?", "howdy there"} {
		if _, hint := w.inOtherWords(bare); !strings.HasPrefix(hint, "Say who you're") {
			t.Fatal(bare, "didn't ask who")
		}
	}
	action, args, err := parsePlayAction("ask porter what they've seen", "ask porter what they've seen")
	if err != nil || action != simulation.ActionSpeak || args.Target != "porter" || args.Speech != simulation.NewsLine {
		t.Fatal(action, args, err)
	}
}

// Each game draws its words from the lists, the same game always the same,
// and over many games every word turns up.
func TestEachGameDrawsItsWords(t *testing.T) {
	seen := map[string]bool{}
	for draw := range uint64(400) {
		w := wordsFor(draw)
		if w != wordsFor(draw) {
			t.Fatal("the same game drew other words")
		}
		seen[w.Wait], seen[w.Greet], seen[w.News] = true, true, true
	}
	for _, list := range [][]string{otherWords.Waiting, otherWords.Greetings, otherWords.News} {
		for _, word := range list {
			if !seen[word] {
				t.Fatal(word, "never drawn")
			}
		}
	}
}

// A greeting or news question typed in everyday words is said as typed.
func TestSaidInOwnWords(t *testing.T) {
	for _, tc := range []struct{ greet, news, line, want string }{
		{"hi", "what's up", "hi porter", "hi"},
		{"hi", "what's up", "what's up, porter?", "what's up"},
		{"hi", "what's up", "whats up porter", "what's up"},
		{"say hello to", "any news", "say hello to porter", "hello"},
		{"wave to", "any news", "wave to porter", ""},
		{"hi", "any news", "look", ""},
	} {
		w := gameWords{Greet: tc.greet, News: tc.news}
		if got := w.saidIn(tc.line); got != tc.want {
			t.Errorf("saidIn(%q) = %q, want %q", tc.line, got, tc.want)
		}
	}
}
