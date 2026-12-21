// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Every sized town has a council of its own people and a hall at the far end
// of the street: an odd number of grown-up members, never the player at the
// start, the setting's own words, and a door on the street.
func TestEveryTownHasACouncil(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{3, 42, 77} {
		for _, size := range []string{TownVillage, TownTown} {
			b := townWith(t, seed, size, 0, -1, nil).town
			c, hall := b.Council, b.hall()
			if c == nil || hall == nil {
				t.Fatal(seed, size, "no council")
			}
			if len(c.Seats) < 3 || len(c.Seats)%2 == 0 {
				t.Error(seed, size, "seats", len(c.Seats))
			}
			for _, s := range c.Seats {
				if s.ID == b.playerID() || b.isChild(s.ID) || s.Until <= townDay(b.now) {
					t.Error(seed, size, "seat", s)
				}
			}
			if b.kindOf(hall).Name != c.Hall || !strings.Contains(b.Entities[hall.Door].Name, c.Hall) || b.Entities[hall.Door].Kind != Door {
				t.Error(seed, size, "hall", c.Hall, b.Entities[hall.Door])
			}
			if err := b.validCouncil(); err != nil {
				t.Error(seed, size, err)
			}
		}
	}
}

// With death in town, the graveyard and the hall share the street's far row.
func TestTheHallStandsBesideTheGraveyard(t *testing.T) {
	t.Parallel()
	b := mysteryTown(t, 42).town
	g, hall := b.graveyard(), b.hall()
	if g == nil || hall == nil || g.Number == hall.Number || b.endRows() != 1 {
		t.Fatal(g, hall)
	}
	if err := b.validCouncil(); err != nil {
		t.Fatal(err)
	}
}
