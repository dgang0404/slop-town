// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestHideAndSeek(t *testing.T) {
	t.Parallel()
	b, g := sportPair(t, "hide-and-seek")
	for i := range 6 {
		checkSportSave(t, b, g)
		if strings.HasPrefix(g.choices()[0], "hide") != (i%2 == 0) {
			t.Fatal(g)
		}
		var line string
		g, line = playSportChoice(t, b, g, i/3)
		if strings.Contains(strings.Split(line, "\n")[0], "farther") || g.Score[0]+g.Score[1] != i+1 || g.Done != (i == 5) {
			t.Fatal(g, line)
		}
	}
}
