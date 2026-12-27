// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// In single player nobody's own words are taken, however they're typed, and
// nothing offers them.
func TestNoTypingInSinglePlayer(t *testing.T) {
	var out, diag bytes.Buffer
	lines := "say to someone: hello there\nsay ask to someone: how are you?\nsay\nwrite to someone: come for tea\nhelp talk\nhelp post\nquit\n"
	if code := runTown([]string{"-play", "-seed", "42", "-town", "village", "-difficulty", "easy"}, strings.NewReader(lines), &out, &diag); code != 0 {
		t.Fatal(code, diag.String())
	}
	if n := strings.Count(out.String(), "for playing with other people"); n < 3 {
		t.Error("refused", n, "times")
	}
	if strings.Contains(out.String(), "YOUR WORDS") || strings.Contains(out.String(), "in your own words") {
		t.Error("typing offered")
	}
}

// A letter needs no typing: it goes in the words the town offers.
func TestALetterNeedsNoTyping(t *testing.T) {
	for _, typed := range []string{"write to Ada Hill", "write to Ada Hill: " + simulation.LetterWords} {
		action, args, err := parsePlayAction(typed, typedLine(typed))
		if err != nil || action != simulation.ActionPost || args.Target != "ada hill" || ownTyped(action, args) {
			t.Error(typed, action, args, err)
		}
	}
	if action, args, err := parsePlayAction("write to Ada Hill: Hello.", "write to ada hill: hello"); err != nil || !ownTyped(action, args) {
		t.Error("an own letter not known for one", err)
	}
}
