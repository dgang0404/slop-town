// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// -town makes a new game with the town size the player chose; difficulty
// says what it is, and the census developer tool lists who lives there.
func TestPlayInAChosenTown(t *testing.T) {
	save := filepath.Join(t.TempDir(), "village.sqlite")
	out := playSave(t, save, "difficulty\n", "-second-table", "-seed", "42", "-town", "9")
	if !strings.Contains(out, "Your town: a town of your own size, with 9 residents, on ") {
		t.Fatal(out)
	}
	if again := playSave(t, save, "difficulty\n"); !strings.Contains(again, "with 9 residents, on ") {
		t.Fatal(again)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"census", "-db", save}, &stdout, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	census := stdout.String()
	if !strings.Contains(census, "a town of your own size, with 9 residents") || !strings.Contains(census, "bakery/baker: baker, spends the day at the bakery") ||
		!strings.Contains(census, "bakery/townsfolk-5: ") || strings.Count(census, "lives in an apartment at ") != 5 {
		t.Fatal(census)
	}
	if plain := playSave(t, filepath.Join(t.TempDir(), "plain.sqlite"), "difficulty\n", "-second-table", "-seed", "42"); strings.Contains(plain, "Your town") {
		t.Fatal(plain)
	}
	stdout.Reset()
	stderr.Reset()
	if code := runBakery([]string{"-play", "-second-table", "-db", filepath.Join(t.TempDir(), "big.sqlite"), "-town", "99"}, strings.NewReader(""), &stdout, &stderr); code == 0 || !strings.Contains(stderr.String(), "7 to 24 residents") {
		t.Fatal(code, stderr.String())
	}
}

// Out and about, a townsperson is written by name: “You see Cedric
// Puddlefoot”, never “the Cedric Puddlefoot”.
func TestTownsfolkAreWrittenByName(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := runBakery([]string{"-play", "-second-table", "-town", "village", "-seed", "42"}, strings.NewReader(strings.Repeat("wait\n", 160)), &stdout, &stderr); code != 0 {
		t.Fatal(code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "You see Cedric Puddlefoot to the south.") || !strings.Contains(out, "Cedric Puddlefoot is inside the bakery.") ||
		strings.Contains(out, "the Cedric") || strings.Contains(out, "The Cedric") {
		t.Fatal(out)
	}
}
