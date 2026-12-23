// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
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
