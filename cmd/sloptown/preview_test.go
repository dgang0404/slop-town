// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A new town opens with a look at what the seed made. Regenerate draws the
// next seed's town, and the game begins in the town shown last; any other
// command begins it and is played. A save that exists opens straight away.
func TestTheNewGameScreen(t *testing.T) {
	save := filepath.Join(t.TempDir(), "new.sqlite")
	out := playSave(t, save, "regenerate\ndifficulty\n", "-seed", "42", "-town", "village")
	next := simulation.NextSeed(42)
	if strings.Count(out, "A look at your town") != 2 || !strings.Contains(out, "A look at your town (seed 42)") ||
		!strings.Contains(out, fmt.Sprintf("A look at your town (seed %d)", next)) {
		t.Fatal(out)
	}
	second := out[strings.Index(out, fmt.Sprintf("(seed %d)", next)):]
	_, street, _ := strings.Cut(second, " people on ")
	street, _, _ = strings.Cut(street, ",")
	if !strings.Contains(out, "on "+street+".\n") || !strings.Contains(out, "Difficulty: medium.") {
		t.Fatal("the game didn't begin in the town shown last:", street, out)
	}
	if again := playSave(t, save, "difficulty\n", "-seed", "42", "-town", "village"); strings.Contains(again, "A look at your town") {
		t.Fatal("a saved town was previewed again")
	}

	out = playSave(t, filepath.Join(t.TempDir(), "begin.sqlite"), "difficulty\n", "-seed", "42", "-town", "village")
	if strings.Count(out, "A look at your town") != 1 || !strings.Contains(out, "Difficulty: medium.") {
		t.Fatal(out)
	}

	out = playSave(t, filepath.Join(t.TempDir(), "hard.sqlite"), "regenerate\ndifficulty\n", "-seed", "42", "-town", "village", "-difficulty", "kinda-hard")
	if strings.Count(out, "A look at your town") != 1 || !strings.Contains(out, "this is the one you get") || strings.Contains(out, "Type regenerate") {
		t.Fatal(out)
	}

}

// Choosing work neither costs a turn nor eats the first command. Once
// saved, the job screen belongs to a new town only.
func TestJobsFirstMorning(t *testing.T) {
	for _, answer := range []string{"job none", "job 1", "job seed"} {
		t.Run(answer, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "job.sqlite")
			out := playSave(t, path, "job 0\n"+answer+"\nshift\nmentor\nwait\nquit\n", "-seed", "42", "-town", "village", "-difficulty", "easy")
			if !strings.Contains(out, "Choose a job from the list.") || strings.Count(out, "Type “mentor” to be reminded who to ask.") != 1 || timedTick(t, path) != 1 {
				t.Fatal("missing job retry, reminder or first turn", out)
			}
			if again := playSave(t, path, "quit\n", "-seed", "42", "-town", "village", "-difficulty", "easy"); strings.Contains(again, "job NUMBER") {
				t.Fatal("asked again on load")
			}
		})
	}
}
