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

// After something is said, the acts are still offered under the follow-ups,
// so there's a way back to Ask…, Promise… and the rest without starting the
// talk again (owner, 26 December 2026).
func TestTheActsComeBackAfterALine(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	text, err := playTalkScene(talkScenes[0], 42, "")
	if err != nil {
		t.Fatal(err)
	}
	_, after, ok := strings.Cut(text, "\n\nYou say, “")
	if !ok {
		t.Fatal("nothing said:\n", text)
	}
	menu, _, _ := strings.Cut(after, "\n> ")
	for _, want := range []string{"Ask…", "More topics…", "End the talk…"} { // A stranger: only the acts that can be done now.
		if !strings.Contains(menu, want) {
			t.Fatalf("no %q after a line:\n%s", want, menu)
		}
	}
	// Use the displayed number, without fixing a position for More topics.
	for _, entry := range menuEntry.FindAllStringSubmatch(menu, -1) {
		if entry[2] != "More topics…" {
			continue
		}
		scene := talkScenes[0]
		scene.steps = []string{"talk", "say ~greet/", entry[1], "bye"}
		text, err := playTalkScene(scene, 42, "")
		if err != nil {
			t.Fatal(err)
		}
		_, opened, ok := strings.Cut(text, "\n> "+entry[1]+"\nMore topics…")
		if !ok || !strings.Contains(opened, "Lie…") {
			t.Fatalf("could not reach Lie through More topics after greeting:\n%s", text)
		}
		return
	}
	t.Fatal("More topics had no number")
}
