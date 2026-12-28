// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The game says how long a town took once it's made, and again when it's
// loaded; a save from before says nothing.
func TestHowLongTheTownTook(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for took, want := range map[time.Duration]string{
		300 * time.Millisecond:  "less than a second",
		3240 * time.Millisecond: "3.2 seconds",
		time.Minute:             "1 minute",
		61 * time.Second:        "1 minute and 1 second",
		150 * time.Second:       "2 minutes and 30 seconds",
	} {
		if got := madeInWords(took); got != want {
			t.Error(took, got)
		}
	}
	save := filepath.Join(t.TempDir(), "town.sqlite")
	visit := func(input string) string {
		return playSave(t, save, input, "-seed", "42", "-town", "village")
	}
	if out := visit("begin\nlook\n"); strings.Count(out, "It took ") != 1 || strings.Contains(out, "This town took") {
		t.Fatal(out)
	}
	if out := visit("look\n"); strings.Count(out, "This town took ") != 1 || strings.Contains(out, "It took ") {
		t.Fatal(out)
	}
}
