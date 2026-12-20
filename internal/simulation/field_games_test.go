// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestShortFieldGames(t *testing.T) {
	for _, name := range []string{"hockey", "rounders", "archery"} {
		b, pair := sportPair(t, name)
		for _, auto := range []bool{false, true} {
			g := pair
			for !g.Done {
				checkSportSave(t, b, g)
				index := g.Round % 2
				if auto {
					index = 2
				}
				var line string
				g, line = playSportChoice(t, b, g, index)
				if line == "" || strings.ContainsAny(line, "{}") || g.Round > g.fieldLimit() {
					t.Fatal(g, line)
				}
			}
			b.installContest(g)
			if g.Round != g.fieldLimit() || b.SportSkills[name][g.Players[1]] == 0 {
				t.Fatal(g)
			}
		}
		town, _ := b.startContest(pair.Players[1], b.TownsfolkID(1), name, b.now)
		for !town.Done {
			if b.playContest(&town, "") == "" {
				t.Fatal(name)
			}
		}
	}
}
