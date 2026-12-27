// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func filesIn(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}

// A game is deleted only on a yes, with its own copies and nobody else's, and
// the last one deleted can be brought back whole.
func TestDeleteAGame(t *testing.T) {
	dir := t.TempDir()
	all := []string{"notes.sqlite", "town-1-before.sqlite", "town-1.sqlite", "town-10.sqlite", "town-2.sqlite"}
	for _, name := range all {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	number := func(n int) string { // Where Town n is in the list just now.
		for i, path := range savedGames(dir) {
			if gameNumber(path) == n {
				return string(rune('1' + i))
			}
		}
		t.Fatal("no town", n)
		return ""
	}
	play := func(input string) (string, string) {
		var out bytes.Buffer
		path, _, err := chooseGame(dir, newLineInput(strings.NewReader(input), io.Discard, nil), &out)
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Base(path), out.String()
	}
	for _, unsure := range []string{"delete\nback\nquit\n", "delete\n" + number(1) + "\nno\nquit\n", "delete " + number(1) + "\n\nquit\n", "delete 9\nquit\n", "delete " + number(1) + "\n"} {
		if play(unsure); !slices.Equal(filesIn(t, dir), all) {
			t.Fatalf("%q deleted something: %v", unsure, filesIn(t, dir))
		}
	}
	_, out := play("delete " + number(1) + "\nyes\nquit\n")
	if got := filesIn(t, dir); !slices.Equal(got, []string{"notes.sqlite", "town-10.sqlite", "town-2.sqlite"}) || !strings.Contains(out, "The copy kept of it goes too.") || !strings.Contains(out, "Deleted Town 1") {
		t.Fatal(got, out)
	}
	if play("bring back\nquit\n"); !slices.Equal(filesIn(t, dir), all) {
		t.Fatal("it didn't all come back", filesIn(t, dir))
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "town-1.sqlite")); string(data) != "town-1.sqlite" {
		t.Error("it came back changed")
	}
	// A new town never takes the number of one that can come back.
	if path, _ := play("delete " + number(10) + "\nyes\nnew\n"); path != "town-11.sqlite" {
		t.Error("a new town is", path)
	}
	play("delete " + number(1) + "\nyes\nquit\n") // Only the last deleted stays.
	if got := filesIn(t, filepath.Join(dir, deletedFolder)); !slices.Equal(got, []string{"town-1-before.sqlite", "town-1.sqlite"}) {
		t.Error("set aside:", got)
	}
	if path, out := play("delete 1\nyes\n\n"); path != "town-3.sqlite" || !strings.Contains(out, "Press Enter for a new game") {
		t.Error("with none left it offers", path, out)
	}
}

// While playing, a copy goes only once it's asked for twice, and never the
// one being played.
func TestDeleteACopy(t *testing.T) {
	root := filepath.Join(t.TempDir(), "town.sqlite")
	out := playSave(t, root, "job seed\nsave as one\nsave as two\ndelete copy one\nload slot two\ndelete copy two for good\ndelete copy three for good\nload original\nquit\n", "-town", "village", "-seed", "42")
	for _, want := range []string{"type “delete copy one for good”", "playing that one now.", "No such saved copy."} {
		if !strings.Contains(out, want) {
			t.Error("no", want, "in", out)
		}
	}
	s := townSession{savePath: root}
	if names, _ := s.slots(); !slices.Equal(names, []string{"one", "two"}) {
		t.Fatal("something went without a yes:", names)
	}
	menu := s.slotMenu(simulation.Scene{})
	last := menu[len(menu)-1]
	if len(last.items) != 2 || last.items[0].sure == "" || last.items[0].items[0].value != "delete copy one for good" {
		t.Fatal(last)
	}
	if out = playSave(t, root, "delete copy one for good\nquit\n"); !strings.Contains(out, "Deleted one.") {
		t.Error(out)
	}
	if names, _ := s.slots(); !slices.Equal(names, []string{"two"}) {
		t.Error("left:", names)
	}
}
