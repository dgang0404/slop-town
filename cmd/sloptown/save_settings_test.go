// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage"
)

// Settings go with the save (owner, 23 December 2026): each save keeps its
// own, a save with none takes the ones last used, and "opens in" stays for
// the whole game.
func TestSettingsGoWithTheSave(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Cleanup(func() { useSaveSettings("") })
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.sqlite"), filepath.Join(dir, "b.sqlite")
	for _, path := range []string{a, b} {
		if err := storage.SetViewSetting(path, "figure", "1"); err != nil { // The save exists.
			t.Fatal(err)
		}
	}
	useSaveSettings("")
	if err := saveSettings(map[string]any{"clock": "12"}); err != nil {
		t.Fatal(err)
	}
	useSaveSettings(a)
	if !clockWanted() {
		t.Fatal("a save with no settings doesn't take the ones last used")
	}
	if err := saveSettings(map[string]any{"clock": "24", "opens_in": opensTerminal}); err != nil {
		t.Fatal(err)
	}
	if raw, _ := storage.ViewSetting(a, saveSettingsKey); !strings.Contains(raw, `"clock":"24"`) || strings.Contains(raw, "opens_in") {
		t.Fatal("the save doesn't keep its own settings, or keeps opens in:", raw)
	}
	useSaveSettings("")
	if err := saveSettings(map[string]any{"clock": "12"}); err != nil {
		t.Fatal(err)
	}
	useSaveSettings(b)
	if !clockWanted() {
		t.Fatal("a new save doesn't start with the settings last used")
	}
	useSaveSettings(a)
	if clockWanted() {
		t.Fatal("a save's own setting is lost to another save's")
	}
	if opensIn() != opensTerminal {
		t.Fatal("opens in isn't kept for the whole game")
	}
}

func TestBracesStayWithTheirTown(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Cleanup(func() { useSaveSettings("") })
	useSaveSettings("")
	// An old global choice should not switch on braces in a fresh town.
	if err := saveSettings(map[string]any{"slots": "on"}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.sqlite"), filepath.Join(dir, "b.sqlite")
	for _, path := range []string{a, b} {
		if err := storage.SetViewSetting(path, "figure", "1"); err != nil {
			t.Fatal(err)
		}
	}
	s := townSession{braces: &slotBraces{}}
	defer s.braces.set(false)
	useSaveSettings(a)
	if slotsWanted() {
		t.Fatal("inherited global braces")
	}
	s.setSlots("slots on")
	useSaveSettings(b)
	if slotsWanted() {
		t.Fatal("copied braces into a different game")
	}
	useSaveSettings(a)
	if !slotsWanted() {
		t.Fatal("lost this town's choice")
	}
	s.setSlots("slots off")
	useSaveSettings(a)
	if slotsWanted() {
		t.Fatal("braces came back after switching off")
	}
}
