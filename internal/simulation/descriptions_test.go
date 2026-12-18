// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestRoomWordsStayWithPlaces(t *testing.T) {
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	cells := []CellPosition{b.Entities[b.playerID()].Placement.Cell}
	for _, bz := range b.Businesses {
		if !b.isGraveyard(&bz) {
			cells = append(cells, bz.Entry)
		}
	}
	seen := map[string]bool{}
	for _, at := range cells {
		s := b.roomWords(at, false)
		b.now += minutesPerDay
		if s == "" || strings.Contains(s, "{") || b.roomWords(at, false) != s {
			t.Fatal(at, s)
		}
		seen[s] = true
	}
	if len(seen) < 2 {
		t.Fatal(seen)
	}
}
