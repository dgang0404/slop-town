// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"
)

// "job arcade" lists every job game with a game window; a number and a
// difficulty starts one with its window and moves; back returns to the list
// and leave closes it, with the town where it was (job_arcade.go).
func TestTheJobArcadeCommand(t *testing.T) {
	input := "look\njob arcade\n9 hard\nnonsense\nback\n1 easy\n1\n2\nback\nleave\nlook\nquit\n"
	var out, diag strings.Builder
	if code := runTown([]string{"-play", "-echo", "-difficulty", "easy", "-town", "large", "-seed", "42"}, strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatal(code, diag.String())
	}
	got := out.String()
	for _, want := range []string{"The job arcade.", "1. The pigeonholes (keeping)", "9. Looking after a patient", "on hard.", "not a move in this game", "on easy.", "Moves: up · down · hold", "┌─ Keeping it steady", "You leave the job arcade."} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got[strings.Index(got, "> job arcade"):])
		}
	}
}
