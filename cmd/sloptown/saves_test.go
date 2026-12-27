// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func playSave(t *testing.T, path, input string, args ...string) string {
	t.Helper()
	var out, diag bytes.Buffer
	if code := runTown(append([]string{"-play", "-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("exit %d: %s", code, &diag)
	}
	return out.String()
}

// On medium a copy of the save is a slot to go back to. Each keeps its own
// clock and journal.
func TestSaveSlotsOnMedium(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	dir := t.TempDir()
	town := filepath.Join(dir, "town.sqlite")
	walk := strings.Join(strings.Split(paceLine(t, "-seed", "42"), "\n")[:2], "\n") + "\n" // Two open squares from the workplace's doorstep.
	out := playSave(t, town, "difficulty\nwait\nsave as before-walk\nsave as before-walk\nsaves\n"+walk+"journal\n", "-seed", "42")
	slot := filepath.Join(dir, "town-before-walk.sqlite")
	for _, want := range []string{
		"Difficulty: medium. You can keep copies of this save with save as NAME and go back to one later. A copy is kept each morning too: type “how to play going back”.",
		"Saved a copy as " + slot + ". To go back to this moment later, type “load slot before-walk”, or start with -db " + slot + ".",
		"There is already a saved copy called before-walk.",
		"Your saved copies\n  “load slot before-walk”" + noteMark + slot,
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	// Saving took no game time: the original went on to tick 3, the copy stayed at 1.
	original, err := storage.SaveCheckpoint(town, scope)
	if err != nil || original.Tick != 3 {
		t.Fatal(original, err)
	}
	back, err := storage.SaveCheckpoint(slot, scope)
	if err != nil || back.Tick != 1 {
		t.Fatal(back, err)
	}
	// Going back: the copy plays on from before the walk, and the original is untouched.
	playSave(t, slot, strings.SplitAfter(walk, "\n")[0]) // One square of the same walk.
	if cp, err := storage.SaveCheckpoint(slot, scope); err != nil || cp.Tick != 2 {
		t.Fatal(cp, err)
	}
	if cp, err := storage.SaveCheckpoint(town, scope); err != nil || cp != original {
		t.Fatal("going back changed the original save", cp, err)
	}
	// A setup flag on reopening doesn't change a save's difficulty.
	if out := playSave(t, town, "difficulty\n", "-difficulty", "hard"); !strings.Contains(out, "Difficulty: medium.") {
		t.Fatal(out)
	}
	if out := playSave(t, town, "save as bad name!\n"); !strings.Contains(out, "Name the copy with letters, numbers, - or _") {
		t.Fatal(out)
	}
}

// Hard and super-hard keep one save with no way back.
func TestNoTakeBacksOnHard(t *testing.T) {
	for _, level := range []string{"hard", "super-hard"} {
		dir := t.TempDir()
		town := filepath.Join(dir, "town.sqlite")
		out := playSave(t, town, "difficulty\nsave as before-walk\nsaves\n", "-seed", "42", "-difficulty", level)
		name := strings.ReplaceAll(level, "-", " ")
		for _, want := range []string{
			"Difficulty: " + name + ". There are no take-backs: this save is the only one, and every visit carries it on.",
			"On " + name + " there are no take-backs, so you can’t keep copies of this save.",
		} {
			if !strings.Contains(out, want) {
				t.Fatal(want, out)
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "town-before-walk.sqlite")); !os.IsNotExist(err) {
			t.Fatal("a copy was made on", level, err)
		}
		if out := playSave(t, town, "difficulty\n"); !strings.Contains(out, "Difficulty: "+name+".") {
			t.Fatal("reopening lost the difficulty", out)
		}
	}
}

func TestSavingNeedsASaveFile(t *testing.T) {
	var out, diag bytes.Buffer
	if code := runTown([]string{"-play", "-seed", "42"}, strings.NewReader("save as x\n"), &out, &diag); code != 0 {
		t.Fatal(code, &diag)
	}
	if !strings.Contains(out.String(), "This visit isn’t being saved. Start with -db PATH to keep a save you can copy.") {
		t.Fatal(out.String())
	}
	out.Reset()
	diag.Reset()
	if code := runTown([]string{"-seed", "42", "-difficulty", "nightmare", "wait"}, strings.NewReader(""), &out, &diag); code == 0 || !strings.Contains(diag.String(), `unknown difficulty "nightmare"`) {
		t.Fatal(code, &diag)
	}
}

func TestSwitchSavedCopies(t *testing.T) {
	root := filepath.Join(t.TempDir(), "[town].sqlite")
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	out := playSave(t, root, "job seed\nwait\nsave as slot-1\nwait\nwait\nload slot slot-1\nwait\nsave as slot-2\nload original\nwait\nload slot ../other\nquit\n", "-town", "village", "-seed", "42")
	for _, text := range []string{"Continuing slot-1.", "Continuing the original save.", "No such saved copy."} {
		if !strings.Contains(out, text) {
			t.Fatal(text, out)
		}
	}
	for path, tick := range map[string]int64{root: 4, slotPath(root, "slot-1"): 2, slotPath(root, "slot-2"): 2} {
		cp, err := storage.SaveCheckpoint(path, scope)
		if err != nil || cp.Tick != tick {
			t.Fatal(path, cp.Tick, err)
		}
	}
	s := townSession{savePath: root}
	if got := s.slotMenu(simulation.Scene{}); len(got) != 8 || got[0].value != "go back to this morning" || got[1].value != "save as slot-3" || got[2].ask == "" || got[5].value != "load slot slot-1" {
		t.Fatal(got)
	}
	if got := s.slotMenu(simulation.Scene{Difficulty: simulation.Hard}); len(got) != 0 {
		t.Fatal(got)
	}
	hard := filepath.Join(t.TempDir(), "hard.sqlite")
	if out := playSave(t, hard, "job seed\nload slot slot-1\nquit\n", "-town", "village", "-difficulty", "hard"); !strings.Contains(out, "no take-backs") {
		t.Fatal(out)
	}
}
