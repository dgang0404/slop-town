// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSkittles(t *testing.T) {
	b := townWith(t, 8, TownLarge, 0, -1, nil).town
	for _, other := range []string{"", b.TownsfolkID(1)} {
		g, _ := b.startContest(b.playerID(), other, "skittles", 23)
		for !g.Done {
			if !g.validPosition() || g.Round > 12 {
				t.Fatal(g)
			}
			data, _ := json.Marshal(g)
			var copy Contest
			if json.Unmarshal(data, &copy) != nil || !copy.validPosition() {
				t.Fatal(copy)
			}
			line := b.playContest(&g, "roll hard")
			if strings.Count(line, "ball ") != 3 || line != b.playContest(&copy, "roll hard") {
				t.Fatal(line)
			}
		}
		if other == "" && g.Round != 6 || other != "" && g.Round != 12 || g.validPosition() {
			t.Fatal(g)
		}
		g.Round = 0
		g.Score[0] = 1
		if g.validPosition() {
			t.Fatal("score before first ball")
		}
	}
}
