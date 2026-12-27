// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Once a body is found, an officer comes for it after a while the seed
// draws, and it's laid out at home: carried there off the street, or laid
// out where it lay at home. Where it happened is still told the same way,
// and the town saves and restores.
func TestTheDeadAreLaidOut(t *testing.T) {
	t.Parallel()
	kinds := map[string]int{}
	for seed := range int64(12) {
		c, found := untilFound(t, seed)
		if !found || c.town.station() == nil {
			continue
		}
		b := c.town
		m := *b.Mystery
		place := b.crimePlace()
		due := b.bearerDue(b.Mystery.Passing)
		if due < m.FoundTick+bearerSoonest || due > m.FoundTick+bearerLatest {
			t.Fatal("the officer is due outside the range", due-m.FoundTick)
		}
		waitFor(t, c, "lay-", minutesPerDay, func() bool { return c.town.Mystery.LaidOut != 0 })
		b = c.town
		if b.Mystery.LaidOut == 0 {
			t.Fatal("seed", seed, "the body was never laid out")
		}
		if b.Mystery.LaidOut < due {
			t.Fatal("laid out before an officer was sent", b.Mystery.LaidOut, due)
		}
		home := b.homeOf(m.Victim)
		if b.homeAt(b.Entities[m.Victim].Placement.Cell) != home || !b.deadLaidOut(m.Victim) {
			t.Fatal("seed", seed, "not laid out at home")
		}
		if got := b.crimePlace(); got != place {
			t.Fatal("where it happened changed:", place, "to", got)
		}
		if (b.Mystery.FellAt != CellPosition{}) != (m.Place == PlaceStreet) {
			t.Fatal("where it fell is kept wrongly", m.Place, b.Mystery.FellAt)
		}
		kinds[m.Place]++
		label, _, state := b.catalogEntityAppearance(m.Victim, b.Entities[m.Victim], true)
		if state != "laid out" || label != b.Entities[m.Victim].Name+", laid out" {
			t.Fatal(label, state)
		}
		for owner, notes := range b.Notebooks {
			if i := slices.IndexFunc(notes, func(n NotebookEntry) bool { return n.Action == SightCarried }); i >= 0 {
				if err := b.validCarriedSighting(owner, notes[i]); err != nil {
					t.Fatal(err)
				}
			}
		}
		if !restores(t, b, c) {
			t.Fatal(b.Validate())
		}
	}
	if kinds[PlaceStreet] == 0 || kinds[PlaceHome] == 0 {
		t.Fatal("not both kinds of laying-out seen", kinds)
	}
}
