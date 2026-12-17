// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Sleeping at home is one command that lasts eight hours. The journal keeps a
// single line for it.
func TestSleepAtHome(t *testing.T) {
	scenario(t)
	town := filepath.Join(t.TempDir(), "town.sqlite")
	out := playSave(t, town, "go home\neast\nsleep\ntime\njournal\n", "-seed", "42")
	for _, want := range []string{"You lie down and go to sleep.", "You wake up."} {
		if !strings.Contains(out, want) {
			t.Fatal(want, out)
		}
	}
	_, book, _ := strings.Cut(out, "My journal\n")
	if strings.Count(book, "I lay down and went to sleep.") != 1 || strings.Contains(book, "keep sleeping") {
		t.Fatal(book)
	}
}
