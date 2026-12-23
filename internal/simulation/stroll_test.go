// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Someone out on an outing stops on the way now and then, a bug lover to look
// for bugs (stroll.go); someone heading home, or not out at all, doesn't.
func TestStopsOnTheWay(t *testing.T) {
	t.Parallel()
	c := townOf(t, 3, TownTown, 0, nil)
	b := c.town
	lover := ""
	for _, id := range b.Residents() {
		if b.isTownsfolk(id) && b.bugFeeling(id) == bugsLoved {
			lover = id
			break
		}
	}
	if lover == "" || len(b.Bugs) == 0 {
		t.Skip("no bug lover in this town")
	}
	e := b.Entities[lover]
	e.Placement = b.Entities[player].Placement
	e.Placement.Cell = b.streetEnd()
	b.Entities[lover] = e
	stops := func(outing string) int {
		e := b.Entities[lover]
		e.Outing = outing
		n := 0
		for tick := int64(1); tick <= 600; tick++ {
			e.OutingDay = townDay(tick)
			act := func(p Proposal) spatialEffect {
				if p.Action == ActionBugs {
					n++
				}
				return spatialEffect{entityID: lover}
			}
			b.strollTurn(lover, e, tick, act)
		}
		return n
	}
	if n := stops(outingWalk); n == 0 {
		t.Fatal("a bug lover out for a walk never stopped for bugs")
	}
	if n := stops(outingHome); n != 0 {
		t.Fatal("someone staying home stopped in the street for bugs", n)
	}
	if n := stops(""); n != 0 {
		t.Fatal("someone not out stopped for bugs", n)
	}
}
