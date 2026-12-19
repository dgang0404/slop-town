// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A turn's news is in bold at a terminal and on the page. The coop read out
// every egg by name there, though look counted them (owner's playtest,
// 19 December 2026).
func TestEggsAreCountedInBold(t *testing.T) {
	var lines []string
	for range 3 {
		lines = append(lines, "\x1b[1mYou see a steak egg in the laying coop.\x1b[0m")
	}
	if got := countAlike(lines, &simulation.Town{}); !slices.Equal(got, []string{"You see three steak eggs in the laying coop."}) {
		t.Fatalf("%q", got)
	}
}
