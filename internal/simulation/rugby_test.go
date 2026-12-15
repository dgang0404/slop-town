// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestRugby(t *testing.T) {
	t.Parallel()
	b, start := sportPair(t, "rugby")
	bad := start
	bad.Rugby.Touches = 6
	if bad.validPosition() {
		t.Fatal("seventh run allowed")
	}
	var tries, stops int
	for seedTurn := range 5 {
		g := start
		g.Started += int64(seedTurn)
		for !g.Done && g.Round < 24 {
			checkSportSave(t, b, g)
			s := g.Rugby
			if (s.Completed%2 == 1) != (g.choices()[0] == "guard the middle") {
				t.Fatal(g)
			}
			var line string
			g, line = playSportChoice(t, b, g, g.Round%2)
			if strings.Contains(line, "for a try.") {
				tries++
			} else if strings.Contains(line, "Sixth touch") {
				if s.Touches != 5 {
					t.Fatal(g)
				}
				stops++
			} else if g.Rugby.Touches != s.Touches+1 || g.Rugby.Metres < s.Metres {
				t.Fatal(g, line)
			}
		}
		if !g.Done || g.Rugby.Completed != 4 || g.validPosition() {
			t.Fatal(g)
		}
		b.installContest(g)
	}
	if tries == 0 || stops == 0 || tries+stops != 20 || b.SportSkills["rugby"][start.Players[1]] != 5 {
		t.Fatal(tries, stops)
	}
}
