// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// Each morning is kept, the last three stay, and going back puts the game
// itself back without losing what was being played.
func TestMorningCopies(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	root := filepath.Join(t.TempDir(), "town-1.sqlite")
	tick := func(path string) int64 {
		t.Helper()
		cp, err := storage.SaveCheckpoint(path, scope)
		if err != nil {
			t.Fatal(path, err)
		}
		return cp.Tick
	}
	morning := func(day string) string { return slotPath(root, morningName+day) }
	out := playSave(t, root, "wait\nwait\nsaves\nhow to play going back\nquit\n", "-town", "village", "-seed", "42", "-difficulty", "easy")
	if got := tick(morning("1")); got != 1 {
		t.Fatal("the first morning", got)
	}
	for _, want := range []string{"“go back to this morning”", "How do I save, load, or undo something?"} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	// Later the same day the copy stays as it was, and going back works twice.
	before := tick(root)
	for n, kept := range []string{"before-going-back-1", "before-going-back-2"} {
		out = playSave(t, root, "go back to this morning\nquit\n")
		if !strings.Contains(out, "Continuing from this morning.") || !strings.Contains(out, "load slot "+kept) || tick(root) != 1 || tick(morning("1")) != 1 {
			t.Fatal(n, tick(root), out)
		}
		if n == 0 && tick(slotPath(root, kept)) != before {
			t.Fatal("what was being played is lost")
		}
	}
	out = playSave(t, root, "load slot before-going-back-1\nload original\ngo back to yesterday morning\nquit\n")
	if !strings.Contains(out, "Continuing before-going-back-1.") || !strings.Contains(out, "That morning isn’t kept. You can type “go back to this morning”.") {
		t.Fatal(out)
	}
	// Only the last three stay.
	for _, day := range []string{"2", "3", "4", "5"} {
		if err := storage.CopySave(root, morning(day)); err != nil {
			t.Fatal(err)
		}
	}
	prune(root, morningName)
	if got := numbered(root, morningName); len(got) != morningsKept || got[0].day != 5 || got[2].day != 3 {
		t.Fatal(got)
	}
	hard := filepath.Join(t.TempDir(), "town-1.sqlite")
	out = playSave(t, hard, "wait\ngo back to this morning\nquit\n", "-town", "village", "-seed", "42", "-difficulty", "hard")
	if !strings.Contains(out, "no take-backs") || len(numbered(hard, morningName)) != 0 {
		t.Fatal(out)
	}
}
