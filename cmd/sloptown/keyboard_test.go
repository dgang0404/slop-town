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
		return []menuChoice{{label: "walk to the crate", value: "walk to the crate"}, {label: "rest", value: "rest"}}, scene, nil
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

// The menu opens in levels: Enter opens a kind, "back" or Esc goes up a
// level, and Enter on a command sends it. Only Up, Down and Enter are needed.
func TestBrowseSubMenus(t *testing.T) {
	scene := &simulation.Scene{}
	menu := func() ([]menuChoice, *simulation.Scene, error) {
		return []menuChoice{
			{label: "look", value: "look"},
			{label: "Go…", items: []menuChoice{{label: "go north", value: "go north"}, {label: "go home", value: "go home"}}},
			{label: "Things…", items: []menuChoice{{label: "the crate…", items: []menuChoice{{label: "walk to the crate", value: "walk to the crate"}, {label: "examine the crate", value: "examine the crate"}}}}},
		}, scene, nil
	}
	down, up, enter, esc := keyboard.KeyArrowDown, keyboard.KeyArrowUp, keyboard.KeyEnter, keyboard.KeyEsc
	for _, tc := range []struct {
		keys []keyboard.Key
		want string
	}{
		{[]keyboard.Key{down, down, enter, down, enter}, "go home"},                                          // Go… → go home.
		{[]keyboard.Key{down, down, enter, up, enter, down, enter, enter, down, enter}, "examine the crate"}, // Go… → back, Things… → the crate… → examine.
		{[]keyboard.Key{down, down, down, enter, enter, esc, esc, up, up, enter}, "look"},                    // Into the crate, Esc twice back to Things…, then up to look.
	} {
		keys := make(chan keyboard.KeyEvent, 16)
		for _, k := range tc.keys {
			keys <- keyboard.KeyEvent{Key: k}
		}
		close(keys)
		if line, _, err := keyLine(keys, io.Discard, menu, false); err != nil || line != tc.want {
			t.Fatal(tc.keys, line, err)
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

// A label that runs onto another row is cleared from every row it stood on.
func TestLongLabelsAreWiped(t *testing.T) {
	for _, tc := range []struct {
		width, cols int
		want        string
	}{{3, 0, "\r     \r"}, {3, 40, "\r     \r"}, {38, 40, "\r\x1b[J"}, {39, 40, "\r\x1b[1A\x1b[J"}, {90, 40, "\r\x1b[2A\x1b[J"}} {
		if got := wipeLine(tc.width, tc.cols); got != tc.want {
			t.Errorf("%d in %d: %q, want %q", tc.width, tc.cols, got, tc.want)
		}
	}
}
