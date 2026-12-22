// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Sleeping at home is one command that lasts eight hours.
func TestSleepAtHome(t *testing.T) {
	scenario(t)
	town := filepath.Join(t.TempDir(), "town.sqlite")
	out := playSave(t, town, "go home\neast\nsleep\ntime\n", "-seed", "42")
	for _, want := range []string{"You lie down and go to sleep.", "You wake up."} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
}

func TestLargeTownWalkHomeOnce(t *testing.T) {
	out := playSave(t, filepath.Join(t.TempDir(), "home.sqlite"), "go out\ngo out\ngo to the post office\ngo home\n", "-town", "large", "-seed", "42", "-difficulty", "easy")
	if len(headingHome.FindAllString(out, -1)) != 1 { // In whichever words the line drew.
		t.Fatal(out)
	}
}

// headingHome is “You head home” in any of its words (spatial-home-enter-*,
// spatial-head-home-walking).
var headingHome = regexp.MustCompile(`You (?:head|go|make your way|wander|head back|set off|walk) home\b`)
