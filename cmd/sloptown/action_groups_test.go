// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// "actions" groups what can be done by what the player wants, with things
// taking the same commands on one line; "actions all" and "actions things"
// give the commands in full. In a conversation, a follow-up shows only the
// choices under the reply, and ? shows how to answer again
// (docs/plans/terminal.md, steps 3 and 4).
func TestGroupedActionsAndShortFollowUps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "town.sqlite")
	var out, diag bytes.Buffer
	input := "actions\nactions things\nactions all\nwalk to the porter\nwhat's up, porter?\n?\n1\nquit\n"
	if code := runTown([]string{"-play", "-echo", "-difficulty", "easy", "-second-table", "-town", "village", "-seed", "42", "-db", path}, strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("exited %d: %s", code, diag.String())
	}
	s := out.String()
	grouped := s[strings.Index(s, "> actions\n"):strings.Index(s, "> actions things")]
	for _, want := range []string{"  Going: go north", "  People\n    walk to, examine: the clerk, the guest, the porter", "the hamburger egg, the meatball egg", "  Your time: practise painting", "Type actions all"} {
		if !strings.Contains(grouped, want) {
			t.Fatalf("grouped list without %q:\n%s", want, grouped)
		}
	}
	if strings.Count(grouped, "\n") > 15 || strings.Contains(grouped, "walk to the hamburger egg") {
		t.Fatalf("the grouped list isn't short:\n%s", grouped)
	}
	things := s[strings.Index(s, "> actions things"):strings.Index(s, "> actions all")]
	all := s[strings.Index(s, "> actions all"):strings.Index(s, "> walk to the porter")]
	if !strings.Contains(things, "  walk to the hamburger egg") || strings.Contains(things, "walk to the porter") ||
		!strings.Contains(all, "  walk to the porter") || !strings.Contains(all, "  examine the hamburger egg") {
		t.Fatalf("a group or the full list is missing commands:\n%s\n%s", things, all)
	}
	talk := s[strings.Index(s, "> what's up, porter?"):]
	first := talk[:strings.Index(talk, "> ?")]
	asked := talk[strings.Index(talk, "> ?"):strings.Index(talk, "> 1")]
	after := talk[strings.Index(talk, "> 1"):]
	if !strings.Contains(first, "What do you say?") || !strings.Contains(first, "Enter a number") ||
		!strings.Contains(asked, "Enter a number") ||
		strings.Contains(after, "What do you say?") || strings.Contains(after, "Enter a number") || !strings.Contains(after, "  1. ") {
		t.Fatalf("the conversation's how-to isn't given once and on asking:\n%s", talk)
	}
}
