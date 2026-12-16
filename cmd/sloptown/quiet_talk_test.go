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
	out := playSave(t, t.TempDir()+"/quiet.sqlite", input, "-pretty", "-echo", "-town", "village", "-difficulty", "easy", "-seed", "42")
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

// After small talk the menu is short, with a way to see every line.
func TestShortMenuInPlay(t *testing.T) {
	names := castNames(t, "-town", "village", "-difficulty", "easy", "-seed", "42")
	input := withCastNames("walk to the porter\nwhat's up, porter?\ncancel\ntalk to porter\ncancel\n", names)
	out := playSave(t, t.TempDir()+"/short.sqlite", input, "-pretty", "-echo", "-town", "village", "-difficulty", "easy", "-seed", "42")
	short := between(out, withCastNames("> what's up, porter?", names), "> cancel")
	if !strings.Contains(short, "  3. ") || strings.Contains(short, "  4. ") || !strings.Contains(short, withCastNames("Type “talk to the porter” for everything you could say.", names)) {
		t.Fatal("not a short menu\n", short)
	}
	full := between(between(out, withCastNames("> talk to porter", names), ""), "", "> cancel")
	if !strings.Contains(full, "  10. ") || strings.Contains(full, "for everything you could say") {
		t.Fatal("talking to them again didn't give every line\n", full)
	}
}

// An exchange's small beats: they see you coming, go back to work as you
// leave, and going in doesn't list the street again.
func TestConnectedBeats(t *testing.T) {
	names := castNames(t, "-town", "village", "-difficulty", "easy", "-seed", "42")
	input := withCastNames("walk to the porter\nhi porter\ngo into the bakery\n", names)
	out := playSave(t, t.TempDir()+"/beats.sqlite", input, "-pretty", "-echo", "-town", "village", "-difficulty", "easy", "-seed", "42")
	if walk := between(out, withCastNames("> walk to the porter", names), withCastNames("> hi porter", names)); !strings.Contains(walk, withCastNames("The porter looks up and sees it's you.", names)) {
		t.Fatal("not seen coming\n", walk)
	}
	in := between(out, "> go into the bakery", "")
	if !strings.Contains(in, names["porter"]+" goes back to work.") || strings.Contains(in, "Outside on the street:") {
		t.Fatal("going in\n", in)
	}
}

// Something seen before that comes back into view unchanged isn't told again
// on a walk: the open cupboard's contents, on the way back down the street.
func TestWalksDontRetellWhatIsUnchanged(t *testing.T) {
	input := "go into the bakery\nopen the cupboard\ngo out to the street\nwalk to the clerk\n"
	out := playSave(t, t.TempDir()+"/walk.sqlite", input, "-pretty", "-echo", "-town", "village", "-difficulty", "easy", "-seed", "42")
	if !strings.Contains(between(out, "> open the cupboard", "> go out"), "recipe book") {
		t.Fatal("opening the cupboard didn't show what's inside\n", out)
	}
	if walk := between(out, "> walk to the clerk", ""); strings.Contains(walk, "In the cupboard:") || strings.Contains(walk, "the open cupboard") {
		t.Fatal("the cupboard was told again\n", walk)
	}
}
