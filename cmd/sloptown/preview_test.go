// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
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

// The beats developer tool lists a character's story moments from a save.
func TestTheBeatsTool(t *testing.T) {
	save := filepath.Join(t.TempDir(), "beats.sqlite")
	playSave(t, save, strings.Repeat("wait\n", 30), "-seed", "42", "-town", "village")
	var stdout, stderr bytes.Buffer
	found := false // Someone in the village has a moment by now; who is the seed's.
	for n := 1; n <= 10 && !found; n++ {
		stdout.Reset()
		code := run([]string{"beats", "-db", save, "-actor", fmt.Sprint("town/townsfolk-", n)}, &stdout, &stderr)
		if code != 0 {
			t.Fatal(code, stderr.String())
		}
		found = strings.Contains(stdout.String(), "Day 1 of spring, ")
	}
	if !found {
		t.Fatal("nobody's moments listed", stdout.String())
	}
	stdout.Reset()
	if code := run([]string{"beats", "-db", save, "-actor", "town/nobody"}, &stdout, &stderr); code == 0 {
		t.Fatal("a story for nobody")
	}
}
