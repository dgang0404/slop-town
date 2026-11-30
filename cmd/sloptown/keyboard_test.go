// SPDX-License-Identifier: GPL-3.0-or-later
//go:build linux || darwin || windows

package main

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/eiannone/keyboard"
)

func TestBrowseWalkAndRestoreDraft(t *testing.T) {
	scene := &simulation.Scene{}
	menu := func() ([]menuChoice, *simulation.Scene, error) {
		return []menuChoice{{"walk to the crate", "walk to the crate"}, {"rest", "rest"}}, scene, nil
	}
	for _, tc := range []struct {
		keys     []keyboard.Key
		want     string
		selected bool
	}{
		{[]keyboard.Key{keyboard.KeyArrowDown, keyboard.KeyArrowDown, keyboard.KeyArrowUp, keyboard.KeyEnter}, "walk to the crate", true},
		{[]keyboard.Key{keyboard.KeyArrowUp, keyboard.KeyArrowUp, keyboard.KeyEsc, keyboard.KeyEnter}, "look", false},
	} {
		keys := make(chan keyboard.KeyEvent, 16)
		for _, r := range "look" {
			keys <- keyboard.KeyEvent{Rune: r}
		}
		for _, k := range tc.keys {
			keys <- keyboard.KeyEvent{Key: k}
		}
		close(keys)
		line, selected, err := keyLine(keys, io.Discard, menu, false)
		if err != nil || line != tc.want || (selected == scene) != tc.selected {
			t.Fatal(line, selected, err)
		}
	}
}

// With arrow-key input, a prompt that runs out of time drops the draft.
func TestKeyLineRunsOut(t *testing.T) {
	keys := make(chan keyboard.KeyEvent, 2)
	timeout := make(chan time.Time, 1)
	timeout <- time.Now()
	menu := func() ([]menuChoice, *simulation.Scene, error) { return nil, nil, nil }
	if line, _, err := keyLineUntil(keys, io.Discard, menu, false, timeout); !errors.Is(err, errTimedOut) || line != "" {
		t.Fatal(line, err)
	}
	// With no limit, keys finish the line as before.
	keys <- keyboard.KeyEvent{Rune: 'w'}
	keys <- keyboard.KeyEvent{Key: keyboard.KeyEnter}
	if line, _, err := keyLineUntil(keys, io.Discard, menu, false, nil); err != nil || line != "w" {
		t.Fatal(line, err)
	}
}
