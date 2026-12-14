// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// On medium, go home takes the player to their apartment and go out brings
// them back. Being home survives reopening the save, and the journal tells
// it in the first person. On easy home is a house, on hard a van, and from
// super hard the baker's basement.
func TestGoHomeToTheApartment(t *testing.T) {
	dir := t.TempDir()
	town := filepath.Join(dir, "town.sqlite")
	out := playSave(t, town, "go home\nopen cupboard\nwalk to cupboard\nopen cupboard\n", "-practice", "-seed", "42")
	for _, want := range []string{
		"You head home to your apartment. You are in your apartment. You see the bed to the east. You see the closed cupboard to the southeast.\n",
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
	if strings.Contains(out, "onto the street. You step onto the street.") {
		t.Fatal("going out said it twice", out)
	}
	for _, want := range []string{
		"You are in your apartment.\nYou see the bed here.\nYou see the open cupboard to the south.",
		"You go out onto the street.",
		"I was in my apartment. I headed home to my apartment.",
		"I went out onto the street.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	// On easy home is a house.
	out = playSave(t, filepath.Join(dir, "easy.sqlite"), "go home\ngo out\njournal\n", "-practice", "-seed", "42", "-difficulty", "easy")
	for _, want := range []string{
		"You head home to your house. You are in your living room. You see the closed pantry to the south. You see the closed wardrobe in your bedroom.\n",
		"I was in my living room. I headed home to my house.",
		"I saw the closed wardrobe in my bedroom.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	// On hard home is a van.
	out = playSave(t, filepath.Join(dir, "hard.sqlite"), "go home\ngo out\njournal\n", "-practice", "-seed", "42", "-difficulty", "hard")
	for _, want := range []string{
		"You climb into your van. You are in your van. You see the mattress here. You see the closed storage box to the east.\n",
		"You climb out onto the street. You see the baker",
		"I was in my van. I climbed into my van.",
		"I climbed out onto the street.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	// From super hard the player stays in the baker's basement, under the
	// bakery: going home walks there, opening the bakery door on the way.
	out = playSave(t, filepath.Join(dir, "super.sqlite"), "go home\ngo out\njournal\n", "-practice", "-seed", "42", "-difficulty", "super-hard")
	for _, want := range []string{
		"You open the door.",
		"You enter the bakery.",
		"You go down to the basement. You are in the basement. The light is dim here. You see the cot to the east. You see the closed old trunk to the southeast.\n",
		"You climb the stairs into the bakery. You enter the bakery.",
		"I was in the basement. I went down to the basement.",
		"I climbed the stairs into the bakery.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
}

// Sleeping at home is one command that lasts eight hours. The journal keeps a
// single line for it.
func TestSleepAtHome(t *testing.T) {
	scenario(t)
	town := filepath.Join(t.TempDir(), "town.sqlite")
	out := playSave(t, town, "go home\neast\nsleep\ntime\njournal\n", "-practice", "-minute-clock", "-seed", "42")
	for _, want := range []string{"You lie down and go to sleep.", "You wake up."} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	_, book, _ := strings.Cut(out, "My journal\n")
	if strings.Count(book, "I lay down and went to sleep.") != 1 || strings.Contains(book, "keep sleeping") {
		t.Fatal(book)
	}
}

// On super hard the story of why the player is in the porter's basement opens
// the game and comes back with difficulty, and the people book names the host.
func TestTheBasementStory(t *testing.T) {
	const story = "A storm blew the roof off your little house, and the salesperson took you in while it's mended."
	out := playSave(t, filepath.Join(t.TempDir(), "super.sqlite"), "difficulty\ngo home\njournal people\n", "-practice", "-seed", "1", "-difficulty", "super-hard")
	for _, want := range []string{
		story + "\nEnter one command per line.",
		"You have 60 seconds to answer each prompt, or you wait.\nType every command in full: there are no one-letter directions. The arrow-key menu of choices is still there.\n" + story,
		"You go down to the basement. You are in the basement. The light is dim here.",
		"The salesperson\nThey’re putting me up in their basement.",
	} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
}

func TestLargeTownWalkHomeOnce(t *testing.T) {
	out := playSave(t, filepath.Join(t.TempDir(), "home.sqlite"), "go home\njournal\n", "-town", "large", "-seed", "42", "-difficulty", "easy", "-second-table")
	if strings.Count(out, "You head home") != 1 || strings.Count(out, "I headed home") != 1 {
		t.Fatal(out)
	}
}
