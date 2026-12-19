// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/view"
)

// A font is kept with the player's settings, beside anything else there. One
// that isn't offered, or a damaged file, gives the usual and is left alone.
func TestChoosingAFont(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if got := readStyle(); got != (view.Style{Font: "usual", Size: "normal"}) {
		t.Fatal(got)
	}
	path, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(path), 0o700)
	os.WriteFile(path, []byte(`{"other":"kept"}`), 0o600)
	s := townSession{web: &mapOutput{Terminal: view.NewTerminal()}}
	for _, items := range fontMenu(true)[:2] {
		for _, c := range items.items {
			if out := s.setFont(c.value); !strings.HasPrefix(out, "The page's font is") || strings.Contains(out, "couldn't") {
				t.Fatal(c.value, out)
			}
		}
	}
	if got := readStyle(); got != (view.Style{Font: "garamond", Size: "larger"}) || s.web.Style() != got {
		t.Fatal(got, s.web.Style())
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), `"kept"`) {
		t.Fatal(string(data))
	}
	if out := s.setFont("font comic"); !strings.Contains(out, "no font called") {
		t.Fatal(out)
	}
	os.WriteFile(path, []byte("{damaged"), 0o600)
	if out := s.setFont("font plex"); !strings.Contains(out, "couldn't be saved") || readStyle().Font != "usual" {
		t.Fatal(out)
	}
	if out := (townSession{}).setFont("font"); !strings.Contains(out, "GNOME Terminal") {
		t.Fatal(out)
	}
}

// Every font that ships has its licence beside it.
func TestFontsCarryTheirLicences(t *testing.T) {
	root := filepath.Join("..", "..", "internal", "view", "assets", "fonts")
	n := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, "ttf") && !strings.HasSuffix(path, "woff2") {
			return err
		}
		n++
		licence, err := os.ReadFile(filepath.Join(filepath.Dir(path), "OFL.txt"))
		if err == nil && !strings.Contains(strings.ToUpper(string(licence)), "SIL OPEN FONT LICENSE") {
			t.Error(path, "has another licence")
		}
		return err
	})
	if err != nil || n < 4 {
		t.Fatal(n, err)
	}
}
