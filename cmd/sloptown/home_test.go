// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// On medium, go home takes the player to their apartment and go out brings
// them back. Being home survives reopening the save, and the journal tells
// it in the first person. On hard home is a van; super hard has none yet.
func TestGoHomeToTheApartment(t *testing.T) {
	dir := t.TempDir()
	town := filepath.Join(dir, "town.sqlite")
	out := playSave(t, town, "go home\nopen cupboard\nwalk to cupboard\nopen cupboard\n", "-practice", "-seed", "42")
	for _, want := range []string{
		"You head home to your apartment. You are in your apartment. You see the closed cupboard to the southeast.\n",
		"You open the cupboard.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	if strings.Contains(out, "lose sight") {
		t.Fatal("going home listed everything left behind", out)
	}
	out = playSave(t, town, "look\ngo out\njournal\n")
	for _, want := range []string{
		"You are in your apartment.\nYou see the open cupboard",
		"You go out onto the street. You step onto the street.",
		"I was in my apartment. I headed home to my apartment.",
		"I went out onto the street.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	// On hard home is a van.
	out = playSave(t, filepath.Join(dir, "hard.sqlite"), "go home\ngo out\njournal\n", "-practice", "-seed", "42", "-difficulty", "hard")
	for _, want := range []string{
		"You climb into your van. You are in your van. You see the closed storage box to the east.\n",
		"You climb out onto the street. You step onto the street.",
		"I was in my van. I climbed into my van.",
		"I climbed out onto the street.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	if out := playSave(t, filepath.Join(dir, "super.sqlite"), "go home\n", "-practice", "-seed", "42", "-difficulty", "super-hard"); !strings.Contains(out, "You have no home to go to here.") {
		t.Fatal(out)
	}
}
