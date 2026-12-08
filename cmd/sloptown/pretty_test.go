// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"
)

// The tidy layout keeps what you did first, groups what you see and where
// people are by place, gathers familiar faces, people met and what went out
// of sight, and bullets the rest.
func TestTheTidyLayout(t *testing.T) {
	plain := func(s string) string { return s }
	got := tidy([]string{
		"You open the door.",
		"You see the baker in the bakery doorway.",
		"The baker is a familiar face.",
		"The Tansy Mossgrove is a familiar face: the bookseller at the bookshop.",
		"You recognize the Ivy Hollyhock from their introduction.",
		"You see the bakery phone inside the bakery.",
		"The bakery door is now open.",
		"The porter is now here.",
		"The Tansy Mossgrove is in the bakery doorway.",
		"You see the clerk sitting to the southwest.",
		"Ivy Hollyhock is outside on the street.",
		"The guest is outside on the street.",
		"You lose sight of the clerk.",
		"You lose sight of the street phone.",
	}, plain)
	want := `You open the door.
  • In the bakery doorway: the baker and Tansy Mossgrove.
  • Inside the bakery: the bakery phone.
  • The bakery door is now open.
  • Beside you: the porter.
  • To the southwest: the clerk (sitting).
  • Outside on the street: Ivy Hollyhock and the guest.
  • Familiar faces: the baker and Tansy Mossgrove (the bookseller at the bookshop).
  • Someone you've met: Ivy Hollyhock.
  • Out of sight now: the clerk and the street phone.`
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if got := tidy([]string{"You wait."}, plain); got != "You wait." {
		t.Fatal(got)
	}
	scene := tidyScene("You are on the street.\nYou see the porter to the south.\nYou see the street phone to the south.", plain)
	if scene != "You are on the street.\n  • To the south: the porter and the street phone." {
		t.Fatal(scene)
	}
}

// -pretty lays a game out tidily, shows the map's key once, and key shows it again.
func TestPrettyPlay(t *testing.T) {
	out := playSave(t, t.TempDir()+"/pretty.sqlite", "go into the bakery\nkey\n", "-second-table", "-seed", "42", "-pretty")
	if !strings.Contains(out, "  • ") || strings.Count(out, mapKey) != 2 {
		t.Fatal(out)
	}
	if plain := playSave(t, t.TempDir()+"/plain.sqlite", "go into the bakery\n", "-second-table", "-seed", "42"); strings.Contains(plain, "  • ") {
		t.Fatal("tidy without -pretty outside a terminal")
	}
}

// Someone at the table is shown as at the table in the tidy layout.
func TestTidyShowsTheTable(t *testing.T) {
	if thing, place := cutPlace("the clerk sitting at the table to the southwest"); thing != "the clerk (at the table)" || place != "to the southwest" {
		t.Fatal(thing, place)
	}
	if thing, _ := cutPlace("the clerk sitting to the southwest"); thing != "the clerk (sitting)" {
		t.Fatal(thing)
	}
}
