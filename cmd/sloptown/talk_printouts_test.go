// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"
)

// A talk printout plays its scene through the terminal's own loop: a
// heading saying who and where, the talk opened, an act chosen from the menu
// on screen and a line of it said, and an answer (talk-printouts.md).
func TestATalkPrintoutPlaysItsScene(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	text, err := playTalkScene(talkScenes[0], 42, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# " + talkScenes[0].title, "Seed 42, day 1, 10:00", "> talk to ", "Greet…", "You say, “", "replies"} {
		if !strings.Contains(text, want) {
			t.Fatalf("no %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Type regenerate") {
		t.Fatal("the new game's preview is in the printout")
	}
}
