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

// In play, help names this game's words, and they work.
func TestTheGamesWordsInPlay(t *testing.T) {
	c, err := simulation.TownSetup{Town: simulation.TownVillage}.NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := c.Scene("town/player")
	if err != nil {
		t.Fatal(err)
	}
	w := wordsFor(scene.WordDraw)
	w.QuickGreetings = scene.QuickGreetings
	names := castNames(t, "-seed", "42")
	input := withCastNames("help\n"+w.Wait+"\ngo into the bakery\n"+w.Greet+" porter\n"+w.News+", porter?\n"+w.Greet+"\n", names)
	out := playSave(t, t.TempDir()+"/words.sqlite", input, "-seed", "42") // The porter already knows the player, so the greeting is a hello.
	for _, want := range []string{w.help(), "You say, “Hi.” The porter ", "You ask, “What's up?” The porter " /* replies, or nods, by their nature */, "Say who you're greeting: " + w.Greet + " NAME."} {
		if want = withCastNames(want, names); !strings.Contains(out, want) {
			t.Fatal(want, "\n", out)
		}
	}
}

func TestGreetingWordsInNewTowns(t *testing.T) {
	w := gameWords{Greet: "howdy", QuickGreetings: true}
	if command, hint := w.inOtherWords("howdy the porter"); command != "greet the porter" || hint != "" {
		t.Fatal(command, hint)
	}
	action, args, err := parsePlayAction("greet porter", "greet porter")
	if err != nil || action != simulation.ActionGreet || args.Target != "porter" {
		t.Fatal(action, args, err)
	}
	names := castNames(t, "-town", "village", "-difficulty", "easy", "-seed", "42")
	out := playSave(t, t.TempDir()+"/hello.sqlite", withCastNames("go into the bakery\nhi porter\nhi porter\nstory\n", names), "-town", "village", "-difficulty", "easy", "-seed", "42")
	if strings.Count(out, "You say, “Hi.”") != 2 || strings.Contains(out, "You introduce yourself") || strings.Contains(out, "I met "+names["porter"]) {
		t.Fatal(out)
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
