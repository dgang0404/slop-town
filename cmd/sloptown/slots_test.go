// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Braces go round what was filled in, and nothing else changes.
func TestBracesGoRoundSlottedWords(t *testing.T) {
	line := func(text string, values ...string) simulation.TraceLine {
		return simulation.TraceLine{ID: "x", Text: text, Values: strings.Join(values, "\x00")}
	}
	lines := []simulation.TraceLine{
		line("You go to the {toilet}. {phrase:better}", "privy", "Much better."),
		line("the {name} is {~wet}.", "Ana Kim", "damp"),
		line("{noun}", "chair"),
		line("You are in {place}. The light is {light}. You see nobody.", "the old shop", "grey"),
		line("by the {thing}", "red chair"),
		line("{n}", "5"),
	}
	for text, want := range map[string]string{
		"You go to the privy. Much better.": "You go to the {privy}. {Much better.}",
		"Ana Kim is damp.":                  "{Ana Kim} is {damp}.",
		"A chair, and an armchair.":         "A {chair}, and an armchair.",
		"The light is grey.":                "The light is {grey}.",
		"It stands by the red chair.":       "It stands by the {red {chair}}.",
		"It is 5 now.":                      "It is 5 now.",
		"Nothing here.":                     "Nothing here.",
	} {
		if got := braceSlots(text, lines); got != want {
			t.Errorf("%q\n got %q\nwant %q", text, got, want)
		}
	}
}

// Turned on in a game, the words said from then on have braces; taken out,
// the text is what it would have been. It's kept for next time, and off again
// the game pays nothing for it.
func TestSlotsOnAndOff(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	play := func(lines ...string) string {
		var out, diag bytes.Buffer
		args := []string{"-seed", "42", "-town", "village", "-difficulty", "easy", "-play"}
		if code := runTown(args, strings.NewReader(strings.Join(lines, "\n")+"\n"), &out, &diag); code != 0 {
			t.Fatal(code, diag.String())
		}
		return out.String()
	}
	plain := play("begin", "look", "go out", "quit")
	if strings.ContainsAny(plain, "{}") {
		t.Fatal("braces before they were asked for")
	}
	marked := play("begin", "slots on", "look", "go out", "quit")
	_, after, _ := strings.Cut(marked, "“slots off” to turn them off.")
	if strings.Count(after, "{") < 5 || strings.Count(after, "{") != strings.Count(after, "}") {
		t.Fatalf("hardly any slots:\n%s", after)
	}
	_, want, _ := strings.Cut(plain, "as you go.\n")
	if bare := strings.NewReplacer("{", "", "}", "").Replace(after); !strings.HasSuffix(strings.TrimSpace(want), strings.TrimSpace(bare)) && !strings.Contains(strings.TrimSpace(want), strings.TrimSpace(bare)) {
		t.Fatalf("the words changed:\n%s\nwithout:\n%s", bare, want)
	}
	if !slotsWanted() {
		t.Fatal("not kept for next time")
	}
	if again := play("begin", "look", "slots off", "look", "quit"); !strings.Contains(again, "{") || slotsWanted() {
		t.Fatalf("not on from the start, or not turned off:\n%s", again)
	}
}
