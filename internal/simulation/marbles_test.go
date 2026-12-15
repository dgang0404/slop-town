// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestMarbles(t *testing.T) {
	t.Parallel()
	b, g := sportPair(t, "marbles")
	var extra bool
	for i := 0; i < 80 && !g.Done; i++ {
		checkSportSave(t, b, g)
		before := g.Score
		var line string
		g, line = playSportChoice(t, b, g, i%2)
		if g.Score[0]-before[0] > 1 || g.Score[0]+g.Score[1]-before[0]-before[1] != strings.Count(line, "one out") {
			t.Fatal(g, line)
		}
		extra = extra || strings.Contains(line, "another shot")
	}
	if !extra || !g.Done || max(g.Score[0], g.Score[1]) != 7 || g.validPosition() {
		t.Fatal(g)
	}
}
