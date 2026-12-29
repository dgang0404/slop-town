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
	if got := readStyle(); got != (view.Style{Font: "usual", Size: "normal", Palette: "kawaii", Sound: "on"}) {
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
	if got := readStyle(); got != (view.Style{Font: "garamond", Size: "larger", Palette: "kawaii", Sound: "on"}) || s.web.Style() != got {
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

// Six palettes, chosen in Settings or by name, each kept with the settings;
// every one the menu offers is styled on the page (owner, 23 December 2026).
func TestChoosingAPalette(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	s := townSession{web: &mapOutput{Terminal: view.NewTerminal()}}
	css, err := os.ReadFile(filepath.Join("..", "..", "internal", "view", "web", "view.css"))
	if err != nil {
		t.Fatal(err)
	}
	menu := fontMenu(true)[2]
	if len(menu.items) != 7 {
		t.Fatal("not seven palettes:", len(menu.items))
	}
	for _, c := range menu.items {
		if out := s.setPalette(c.value); !strings.HasPrefix(out, "The page's colours are") || strings.Contains(out, "couldn't") {
			t.Fatal(c.value, out)
		}
		if id := readStyle().Palette; id != "dark" && !strings.Contains(string(css), `:root[data-palette="`+id+`"]`) {
			t.Fatal("no colours on the page for", id)
		}
	}
	if out := s.setPalette("palette night"); readStyle().Palette != "night" || s.web.Style().Palette != "night" {
		t.Fatal(out)
	}
	if out := s.setPalette("palette usual"); readStyle().Palette != "kawaii" {
		t.Fatal(out)
	}
	if out := s.setPalette("palette dark mode"); readStyle().Palette != "dark" {
		t.Fatal(out)
	}
	if out := s.setPalette("palette neon"); !strings.Contains(out, "no palette called") {
		t.Fatal(out)
	}
}
