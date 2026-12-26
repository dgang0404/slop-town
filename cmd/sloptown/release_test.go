// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/storage"
)

// The download offers the last game first, the others by number, and a new
// one that never lands on an old save.
func TestChooseGame(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if path, ok, _ := chooseGame(dir, newLineInput(strings.NewReader(""), io.Discard, nil), &out); !ok || filepath.Base(path) != "town-1.sqlite" || out.Len() != 0 {
		t.Fatal("the first game should just begin", path, ok, out.String())
	}
	for i, name := range []string{"town-2.sqlite", "town-1.sqlite", "town-1-before.sqlite", "notes.sqlite"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		when := time.Now().Add(time.Duration(i-10) * time.Hour)
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
	}
	for input, want := range map[string]string{"\n": "town-1.sqlite", "2\n": "town-2.sqlite", "new\n": "town-3.sqlite", "9\nwhat\n1\n": "town-1.sqlite", "quit\n": "", "": ""} {
		out.Reset()
		path, ok, _ := chooseGame(dir, newLineInput(strings.NewReader(input), io.Discard, nil), &out)
		if ok != (want != "") || ok && filepath.Base(path) != want {
			t.Errorf("%q chose %q, want %q", input, path, want)
		}
		if strings.Contains(out.String(), "before") || strings.Contains(out.String(), "notes") {
			t.Error("a copy or another file was offered:", out.String())
		}
	}
}

// Started with nothing typed, a download makes a game, saves it beside
// itself and goes on with it next time; its packs are found beside it too.
func TestLaunch(t *testing.T) {
	oldDirs, oldTown := content.SearchDirs, newGameTown
	t.Cleanup(func() { content.SearchDirs, newGameTown = oldDirs, oldTown })
	newGameTown = "village"
	home := t.TempDir()
	releaseDirs(home)
	pack := filepath.Join(home, "content", "a-pack")
	if err := content.Scaffold(pack, "a-pack"); err != nil {
		t.Fatal(err)
	}
	if found, err := content.Find("a-pack"); err != nil || found != pack {
		t.Fatal("the pack beside the game wasn't found", found, err)
	}
	play := func(input string) string {
		var out, diag bytes.Buffer
		if code := launch(home, true, strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatal(code, diag.String())
		}
		return out.String()
	}
	play("wait\nquit\n")
	saves := savedGames(filepath.Join(home, "saves"))
	if len(saves) != 1 {
		t.Fatal("no save beside the game", saves)
	}
	name := storage.PlayerName(saves[0]) // Whose game it is, in the list (owner, 26 December 2026).
	if name == "" {
		t.Fatal("no character's name in the save")
	}
	if again := play("\ntime\nquit\n"); !strings.Contains(again, "Town 1: "+name+", last played") || strings.Contains(again, "A new game") {
		t.Fatal("it didn't go on with the saved game:", again)
	}
	if len(savedGames(filepath.Join(home, "saves"))) != 1 {
		t.Fatal("going on made another game")
	}
}
