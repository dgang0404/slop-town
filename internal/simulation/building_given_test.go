// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// The home a builder leaves goes to somebody who sleeps at the shelter or
// lodges at the inn, and it's theirs from then on.
func TestAnOldHomeIsGivenOut(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	needy := b.needsHome()
	if needy == "" {
		t.Fatal("nobody here needs a home")
	}
	i := slices.IndexFunc(b.Homes, func(h Home) bool {
		return len(h.household()) == 2 && h.Over == "" && !b.castHome(&h) && !b.isChild(h.Owner)
	})
	if i < 0 {
		t.Fatal("no couple")
	}
	id, old := b.Homes[i].Owner, b.Homes[i].FloorID
	at, plan := b.freePlots()[0], BuildPlan{Walls: b.wallsHere()[0], Rooms: 1}
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: id, Door: at.door, Plan: plan, Asked: 1, Given: 1, Goes: plan.goes(), Done: 3}}
	b.Council = cl
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	b.raiseHouse(id)
	b.moveIn(id, "")
	was, fond := b.homeOf(needy).FloorID, b.Entities[needy].Affection[id]
	beds := len(b.onFloor(Bed, was))
	b.giveHomes(4)
	if h := b.homeOf(needy); h.FloorID != was {
		t.Fatal("given out the next morning")
	}
	b.giveHomes(8)
	h := b.homeOf(needy)
	t.Log(needy, "from", was, "to", h.FloorID, h.Kind, b.Entities[h.Door].Name)
	if h.FloorID != old || !b.rehomed(needy) || b.shelterRegularOf(needy) || b.needsHome() == needy || b.Entities[needy].Affection[id] <= fond {
		t.Fatal("it wasn't theirs, or did nothing for them", fond, b.Entities[needy].Affection[id])
	}
	if len(b.onFloor(Bed, h.FloorID)) < beds || b.larderOn(h.FloorID) == "" {
		t.Fatal("their things were left behind")
	}
	if b.homeOf(id) != b.builtBy(id) {
		t.Fatal("the builder's home went astray")
	}
	b.giveHomes(9)
	if b.homeOf(needy).FloorID != old {
		t.Fatal("moved again")
	}
	if !restores(t, b, c) {
		t.Fatal("it doesn't save", b.Validate())
	}
}
