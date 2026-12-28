// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"github.com/dgang0404/slop-town/internal/simulation"
	"strings"
	"testing"
)

// With emojis off, the game's text keeps its words and drops the emojis
// beside them, and the space before each.
func TestEmojisCanBeLeftOut(t *testing.T) {
	for in, want := range map[string]string{
		"Lina replies, “Ha!” 😂":         "Lina replies, “Ha!”",
		"Lina replies, “Fine.” ☺️ Then": "Lina replies, “Fine.” Then",
		"No emojis here.":               "No emojis here.",
		"“Wed!” 🫣\nNext line.":          "“Wed!”\nNext line.",
	} {
		if got := withoutEmojis(in); got != want {
			t.Fatalf("%q: got %q", in, got)
		}
	}
	var out strings.Builder
	w := withEmojis(&out, &emojiSetting{on: true})
	w.Write([]byte("“Ha!” 😂"))
	if out.String() != "“Ha!” 😂" {
		t.Fatal("left out while on:", out.String())
	}
}

// Set to faces, a turn shows the text face the town picked in its emoji's
// place, and a brace a word released reaches the screen as a brace (owner,
// 24 December 2026).
func TestTextFacesAndReleasedBraces(t *testing.T) {
	r := simulation.Result{Message: "You joke. They reply, “Ha!” 😂", Emoji: "😂", Face: `¯\_(ツ)_/¯`}
	if got := (&emojiSetting{on: true, faces: true}).shown(r); got != `You joke. They reply, “Ha!” ¯\_(ツ)_/¯` {
		t.Fatal(got)
	}
	if got := (&emojiSetting{on: true}).shown(r); got != r.Message {
		t.Fatal(got)
	}
	var out strings.Builder
	fmt.Fprint(withReleased(&out), simulation.Released("x")+"if a \uE000 b \uE001")
	if out.String() != "xif a { b }" {
		t.Fatalf("%q", out.String())
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := townSession{emojis: emojisWanted()}
	if !s.emojis.on || !s.emojis.faces { // The usual (owner, 28 December 2026).
		t.Fatal("no text faces to begin with")
	}
	if s.setEmojis("emojis on"); emojisWanted().faces || !emojisWanted().on {
		t.Fatal("pictures weren't kept")
	}
	if msg := s.setEmojis("emojis faces"); !s.emojis.on || !s.emojis.faces || !strings.Contains(msg, "text faces") {
		t.Fatal(msg)
	}
	if s.setEmojis("emojis both"); !emojisWanted().both || s.emojis.shown(r) != `You joke. They reply, “Ha!” 😂 ¯\_(ツ)_/¯` {
		t.Fatal(s.emojis.shown(r)) // Both at once (owner, 28 December 2026).
	}
	if s.setEmojis("emojis off"); s.emojis.on || s.emojis.faces {
		t.Fatal("still on")
	}
}

// One kind of apostrophe on screen, the curly one, except in a typed command
// shown back or in code (owner, 24 December 2026).
func TestApostrophesAreCurled(t *testing.T) {
	for in, want := range map[string]string{
		"I'd like that. I haven’t the time.": "I’d like that. I haven’t the time.",
		"O'Brien's cat":                      "O’Brien’s cat",
		"> talk to O'Brien\nIt's late.":      "> talk to O'Brien\nIt’s late.",
		"'Quoted' alone":                     "'Quoted' alone",
		"if x == 'a' \uE000 y \uE001":        "if x == 'a' \uE000 y \uE001",
	} {
		if got := curled(in); got != want {
			t.Errorf("curled(%q) = %q, want %q", in, got, want)
		}
	}
}
