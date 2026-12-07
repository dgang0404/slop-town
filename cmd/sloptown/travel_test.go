// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// places lists where the player has been, and travel takes them back to an
// entrance in one command, across a restart. On hard there is no fast travel.
func TestPlacesAndFastTravel(t *testing.T) {
	dir := t.TempDir()
	town := filepath.Join(dir, "easy.sqlite")
	enter := "open the painted door\nenter the bakery\nlook\n"
	out := playSave(t, town, "places\n"+enter+"go home\nplaces\n", "-practice", "-second-table", "-seed", "42", "-difficulty", "easy")
	if !strings.Contains(out, "You haven't been into anywhere yet.\nType travel to NAME to fast travel to a place's entrance from anywhere.") {
		t.Fatal("opening places", out)
	}
	if !strings.Contains(out, "Places you've been\n  home: your house\n  the bakery\n") {
		t.Fatal("remembered places", out)
	}
	out = playSave(t, town, "fast travel to the bakery\njournal\n", "-practice", "-second-table", "-seed", "42", "-difficulty", "easy")
	if !strings.Contains(out, "You arrive outside the bakery.") || !strings.Contains(out, "I arrived outside the bakery.") {
		t.Fatal(out)
	}
	out = playSave(t, filepath.Join(dir, "hard.sqlite"), "go into the bakery\nplaces\ntravel to the bakery\n", "-practice", "-seed", "42", "-difficulty", "hard")
	for _, want := range []string{"You haven't been into anywhere yet.\nThere is no fast travel on hard.", "There is no fast travel on hard."} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
}
