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
	out := playSave(t, town, "places\ngo into the bakery\ngo home\nplaces\n", "-practice", "-seed", "42", "-difficulty", "easy")
	for _, want := range []string{
		"You haven't been into anywhere yet.\nType travel to NAME to fast travel to a place's entrance from anywhere.",
		"Places you've been\n  the bakery\n  home: your house\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	out = playSave(t, town, "fast travel to the bakery\njournal\n")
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
