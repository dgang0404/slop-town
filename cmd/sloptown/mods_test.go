// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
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
