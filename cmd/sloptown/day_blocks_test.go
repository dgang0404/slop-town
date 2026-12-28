// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/view"
	"github.com/eiannone/keyboard"
)

// Two days in a handful of lines, each minute of them played.
func TestADayInBlocks(t *testing.T) {
	t.Parallel()
	in := "job 5\nplan\nplan nonsense\nplan rest, sleep\nshift\nplan work, rest\n" + strings.Repeat("carry on\n", 12) + "calendar\n"
	out := playSave(t, filepath.Join(t.TempDir(), "days.sqlite"), in, "-seed", "42", "-town", "15", "-difficulty", "easy") // Everybody's first day is off.
	_, out, _ = strings.Cut(out, "Enter one command")
	for _, want := range []string{"What’s the day for? You can plan ", "“nonsense” isn’t something to plan", "Next, sleep.", "work over for the day", "Next, rest.", "That’s all you’d planned."} {
		if !strings.Contains(strings.ReplaceAll(out, "'", "’"), want) {
			t.Fatal(want, out)
		}
	}
	if !strings.Contains(out, "Day 2 of spring") {
		t.Fatal("not the next evening", out)
	}
	for _, not := range []string{"carry on?", " plays 1-1.", "A customer is waiting"} {
		if strings.Contains(out, not) {
			t.Fatal("told", not, out)
		}
	}
	n := strings.Count(out, "\n") - strings.Count(out, "in the middle of anything") // Not the carry ons there was no need of.
	if n > 110 {
		t.Fatal("too much to read", n, out)
	}
}

// Any key, or anything typed, hands a day back; piped lines wait their turn.
func TestLookingForAKey(t *testing.T) {
	keys, typed := make(chan keyboard.KeyEvent, 1), make(chan string, 1)
	events := make(chan view.TerminalInput, 3)
	var held heldPrompt
	if _, err := lookNow(nil, keys, typed, events, &held); !errors.Is(err, errTimedOut) {
		t.Fatal(err)
	}
	served := false
	events <- view.TerminalInput{Serve: func() { served = true }}
	if _, err := lookNow(nil, keys, typed, events, &held); !errors.Is(err, errTimedOut) || !served {
		t.Fatal("the page wasn't answered", err)
	}
	keys <- keyboard.KeyEvent{Rune: 'w'}
	if _, err := lookNow(nil, keys, typed, events, &held); err != nil || string(held.draft) != "w" {
		t.Fatal(err, held.draft)
	}
	typed <- "wait"
	if line, err := lookNow(nil, keys, typed, events, &held); err != nil || line != "wait" {
		t.Fatal(line, err)
	}
	l := lineInput{in: strings.NewReader("wait\n")}
	if l.look(nil) {
		t.Fatal("a piped line stopped it")
	}
}
