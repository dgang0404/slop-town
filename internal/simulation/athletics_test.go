// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestAthletics(t *testing.T) {
	t.Parallel()
	b, pair := sportPair(t, "athletics")
	for _, other := range []string{pair.Players[1], ""} {
		g := pair
		g.Players[1] = other
		for i := range 7 {
			checkSportSave(t, b, g)
			bad := g
			bad.Best[1] = 2000
			if bad.validPosition() {
				t.Fatal("impossible mark")
			}
			var line string
			g, line = playSportChoice(t, b, g, i%2)
			if g.Done != (i == 6) || strings.Contains(line, "seconds") != (i == 0) || i > 0 && !strings.Contains(line, "foul") && !strings.Contains(line, "metres") {
				t.Fatal(g, line)
			}
			if other == "" && (i == 3 || i == 6) && !strings.Contains(line, "Best ") && !strings.Contains(line, "No legal ") {
				t.Fatal("missing result", line)
			}
			if (i == 0 || i == 3 || i == 6) && g.Best != [2]int{} {
				t.Fatal("mark carried over")
			}
		}
		if other != "" && g.Score == [2]int{} || other == "" && g.Score != [2]int{} {
			t.Fatal(g)
		}
	}
}
