// SPDX-License-Identifier: GPL-3.0-or-later
//go:build linux || darwin || windows

package main

import (
	"io"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/eiannone/keyboard"
)

// Changing a setting leaves its list open, so another can be changed; any
// other choice goes back to the prompt.
func TestASettingLeavesItsListOpen(t *testing.T) {
	story := false
	menu := func() ([]menuChoice, *simulation.Scene, error) {
		narration := menuChoice{label: "Use story narration", value: "narration story"}
		if story {
			narration = menuChoice{label: "Use brief narration", value: "narration brief"}
		}
		settings := []menuChoice{explained("Map key", "key", "the marks"), narration,
			{label: "Text size…", items: []menuChoice{{label: "Large", value: "text large"}, {label: "Larger", value: "text larger"}}}}
		staying(settings)
		return []menuChoice{{label: "look", value: "look"}, opens("Settings", "sizes and tips", settings)}, &simulation.Scene{}, nil
	}
	down, enter := keyboard.KeyArrowDown, keyboard.KeyEnter
	var held heldPrompt
	choose := func(want string, pressed ...keyboard.Key) {
		t.Helper()
		keys := make(chan keyboard.KeyEvent, 16)
		for _, k := range pressed {
			keys <- keyboard.KeyEvent{Key: k}
		}
		close(keys)
		if line, _, err := editLine(keys, io.Discard, menu, false, nil, nil, &held, nil); err != nil || line != want {
			t.Fatalf("got %q, want %q: %v", line, want, err)
		}
	}
	choose("narration story", down, down, enter, down, enter) // Settings…, the second one.
	story = true
	choose("narration brief", enter)                            // Still on it, under its new name.
	choose("text large", down, enter, enter)                    // The one below, opened.
	choose("text larger", down, enter)                          // Still among the sizes.
	choose("key", keyboard.KeyEsc, down, down, enter)           // Up a level, past the way back, to the top of the list.
	choose("look", keyboard.KeyEsc, keyboard.KeyArrowUp, enter) // And out.
	if len(held.path) != 0 {
		t.Fatal("a choice that isn't a setting kept its list open", held.path)
	}
}

func TestTipsCanBeHidden(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	s := townSession{tips: &tipSwitch{}}
	if got := s.setTips("tips off"); !s.tips.hidden() || !strings.Contains(got, "hidden") || readStyle().Tips != "off" {
		t.Fatal(got, readStyle())
	}
	choices := []menuChoice{opens("Settings", "a tip", []menuChoice{explained("Map key", "key", "another")})}
	withoutTips(choices)
	if choices[0].label != "Settings…" || choices[0].items[0].label != "Map key" || choices[0].items[0].value != "key" {
		t.Fatal(choices)
	}
	if err := saveStyle(readStyle()); err != nil || readStyle().Tips != "off" { // Choosing a font keeps it.
		t.Fatal(err, readStyle())
	}
	if s.setTips("tips on"); s.tips.hidden() || readStyle().Tips == "off" {
		t.Fatal(readStyle())
	}
}
