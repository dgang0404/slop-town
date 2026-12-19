// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeAdultPack(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "plain-adult")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := `{"manifest_version":1,"content_api":1,"id":"plain-adult","version":1,"dependencies":[],"adult":true}`
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lists.json"), []byte(`{"lines":{"plain-hello":"A quiet hello."}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestAnAdultPackAsksOnceAndTheSaveNamesIt(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	pack := writeAdultPack(t)
	save := filepath.Join(t.TempDir(), "adult.sqlite")
	out := playSave(t, save, "yes\ndifficulty\n", "-seed", "42", "-town", "village", "-mod", pack)
	if !strings.Contains(out, "18 or over") || !strings.Contains(out, "plain-adult") {
		t.Fatal(out)
	}
	// The same machine does not ask again.
	again := playSave(t, save, "difficulty\n")
	if strings.Contains(again, "18 or over") || !strings.Contains(again, "plain-adult") {
		t.Fatal(again)
	}
	// A new machine asks again when the save is opened.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	opened := playSave(t, save, "yes\ndifficulty\n")
	if !strings.Contains(opened, "18 or over") || !strings.Contains(opened, "This save was made with: plain-adult.") {
		t.Fatal(opened)
	}
}

func TestAnAdultPackStaysOffWithoutAYes(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	pack := writeAdultPack(t)
	var stdout, stderr strings.Builder
	code := runTown([]string{"-play", "-db", filepath.Join(t.TempDir(), "no.sqlite"), "-town", "village", "-mod", pack}, strings.NewReader("no\n"), &stdout, &stderr)
	if code == 0 || !strings.Contains(stderr.String(), "18 or over") {
		t.Fatal(code, stderr.String(), stdout.String())
	}
}
