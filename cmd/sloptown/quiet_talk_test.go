// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Who comes and goes waits while you talk, and is told once the talk pauses.
func TestSceneNotesWaitDuringTalk(t *testing.T) {
	input := "walk to the porter\nhi porter\nwhat's up, porter?\ncancel\nwait\n"
	out := playSave(t, t.TempDir()+"/quiet.sqlite", input, "-pretty", "-echo", "-second-table", "-town", "village", "-difficulty", "easy", "-seed", "42")
	talk := between(out, "> hi porter", "> wait")
	for _, held := range []string{"You notice the baker", "To the north: the porter.", "goes out of sight", "To the north: the baker."} {
		if strings.Contains(talk, held) {
			t.Fatalf("told during the talk: %q\n%s", held, talk)
		}
	}
	if after := between(out, "> wait", ""); !strings.Contains(after, "the baker") {
		t.Fatal("the baker wasn't told once the talk paused\n", after)
	}
	var b *simulation.Town
	if b.HoldsSceneDuringTalk() {
		t.Fatal("no town holds the scene")
	}
}

func between(s, from, to string) string {
	_, s, _ = strings.Cut(s, from)
	if to != "" {
		s, _, _ = strings.Cut(s, to)
	}
	return s
}
