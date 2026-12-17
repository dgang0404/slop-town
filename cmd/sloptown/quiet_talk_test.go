// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Who comes and goes waits while you talk, and is told once the talk pauses.
// On seed 2 someone at the table's end of the street goes out of sight
// during the talk (seed 4 until the player started on the workplace's
// doorstep, and seed 42's baker before the workplace had its own floor).
func TestSceneNotesWaitDuringTalk(t *testing.T) {
	names := castNames(t, "-town", "village", "-difficulty", "easy", "-seed", "2")
	input := toTable(t, "-town", "village", "-difficulty", "easy", "-seed", "2") + // From the workplace's doorstep.
		withCastNames("walk to the clerk\nhi clerk\nwhat's up, clerk?\nwhat's up, clerk?\nwhat's up, clerk?\ncancel\nwait\n", names)
	out := playSave(t, t.TempDir()+"/quiet.sqlite", input, "-pretty", "-echo", "-town", "village", "-difficulty", "easy", "-seed", "2")
	talk := between(out, withCastNames("> hi clerk", names), "> wait")
	for _, held := range []string{"You notice ", "goes out of sight", "draws closer", "To the north:"} {
		if strings.Contains(talk, held) {
			t.Fatalf("told during the talk: %q\n%s", held, talk)
		}
	}
	if after := between(out, "> wait", ""); !strings.Contains(after, "goes out of sight") {
		t.Fatal("nobody was told once the talk paused\n", after)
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
	input := withCastNames("go into the bakery\nwhat's up, porter?\ncancel\ntalk to porter\ncancel\n", names) // Beside you at work (workplace_floor.go).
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
	input := nearTable(t, "-town", "village", "-difficulty", "easy", "-seed", "42") + // In sight of the table, from the workplace's doorstep.
		withCastNames("walk to the clerk\nhi clerk\ngo into the bakery\nhi baker\nwalk to the cupboard\n", names)
	out := playSave(t, t.TempDir()+"/beats.sqlite", input, "-pretty", "-echo", "-town", "village", "-difficulty", "easy", "-seed", "42")
	if walk := between(out, withCastNames("> walk to the clerk", names), withCastNames("> hi clerk", names)); !strings.Contains(walk, withCastNames("The clerk looks up and sees it's you.", names)) {
		t.Fatal("not seen coming\n", walk)
	}
	if in := between(out, "> go into the bakery", withCastNames("> hi baker", names)); strings.Contains(in, "Outside on the street:") {
		t.Fatal("going in\n", in)
	}
	if away := between(out, "> walk to the cupboard", ""); !strings.Contains(away, names["baker"]+" goes back to work.") {
		t.Fatal("leaving them\n", away)
	}
}

// Something seen before that comes back into view unchanged isn't told again:
// the open cupboard's contents, going back into the bakery.
func TestWalksDontRetellWhatIsUnchanged(t *testing.T) {
	input := "go into the bakery\nwalk to the cupboard\nopen the cupboard\ngo out to the street\ngo into the bakery\n"
	out := playSave(t, t.TempDir()+"/walk.sqlite", input, "-pretty", "-echo", "-town", "village", "-difficulty", "easy", "-seed", "42")
	if !strings.Contains(between(out, "> open the cupboard", "> go out"), "recipe book") {
		t.Fatal("opening the cupboard didn't show what's inside\n", out)
	}
	if back := out[strings.LastIndex(out, "> go into the bakery"):]; strings.Contains(back, "In the cupboard:") || strings.Contains(back, "the open cupboard") || strings.Contains(back, "recipe book") {
		t.Fatal("the cupboard was told again\n", back)
	}
}
