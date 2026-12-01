// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/content"
)

// -mod makes a new town with a content pack; the save remembers it, so later
// visits need no -mod, and difficulty names the packs.
func TestPlayWithAContentPack(t *testing.T) {
	save := filepath.Join(t.TempDir(), "modded.sqlite")
	pack := filepath.Join("..", "..", "content", "example-lists")
	out := playSave(t, save, "difficulty\n", "-second-table", "-seed", "42", "-mod", pack)
	if !strings.Contains(out, "Made with content packs: example-lists (version 1).") {
		t.Fatal(out)
	}
	if again := playSave(t, save, "difficulty\n"); !strings.Contains(again, "Made with content packs: example-lists (version 1).") {
		t.Fatal(again)
	}
	if plain := playSave(t, filepath.Join(t.TempDir(), "plain.sqlite"), "difficulty\n", "-second-table", "-seed", "42"); strings.Contains(plain, "content packs") {
		t.Fatal(plain)
	}
	// A pack that won't load stops the start, saying why.
	var stdout, stderr bytes.Buffer
	code := runBakery([]string{"-play", "-db", filepath.Join(t.TempDir(), "bad.sqlite"), "-mod", filepath.Join(t.TempDir(), "missing")}, strings.NewReader(""), &stdout, &stderr)
	if code == 0 || !strings.Contains(stderr.String(), "content pack:") {
		t.Fatal(code, stderr.String())
	}
}

// newmod starts a pack in mods/, mods lists what the game can find, and -mod
// takes a pack by its ID, bringing what it depends on.
func TestMakeAndPlayAMod(t *testing.T) {
	mods := t.TempDir()
	old := content.SearchDirs
	content.SearchDirs = []string{mods, filepath.Join("..", "..", "content")}
	t.Cleanup(func() { content.SearchDirs = old })
	var stdout, stderr bytes.Buffer
	if code := run([]string{"newmod", "my-town"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "-mod my-town") {
		t.Fatal(code, stdout.String(), stderr.String())
	}
	lists := `{"keepsakes":{"entries":[{"id":"tin-whistle","name":"tin whistle","use":"You play a tune and hear yourself in it."}]}}`
	manifest := `{"manifest_version":1,"content_api":1,"id":"my-town","version":1,"dependencies":["example-lists"]}`
	if err := os.WriteFile(filepath.Join(mods, "my-town", "lists.json"), []byte(lists), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mods, "my-town", "manifest.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	if code := run([]string{"mods"}, &stdout, &stderr); code != 0 || !strings.Contains(stdout.String(), "my-town (version 1, ") ||
		!strings.Contains(stdout.String(), "needs example-lists: keepsakes") || !strings.Contains(stdout.String(), "example-lists (version 1") {
		t.Fatal(stdout.String())
	}
	out := playSave(t, filepath.Join(t.TempDir(), "mine.sqlite"), "difficulty\n", "-second-table", "-seed", "42", "-mod", "my-town")
	if !strings.Contains(out, "Made with content packs: example-lists (version 1), my-town (version 1).") {
		t.Fatal(out)
	}
	stdout.Reset()
	if code := run([]string{"newmod", "my-town"}, &stdout, &stderr); code == 0 {
		t.Fatal("newmod overwrote a pack")
	}
}
