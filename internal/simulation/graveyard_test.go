// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A town with death in it has a graveyard at the far end of its street,
// past every home, kept by a sexton with no other work; a town without death has none. Its gate is locked
// at night, and townsfolk don't choose it for an outing. Only a town with
// too few grown-ups to spare one goes without.
func TestTheGraveyard(t *testing.T) {
	t.Parallel()
	if townWith(t, 42, TownVillage, 0, -1, nil).town.graveyard() != nil {
		t.Fatal("a graveyard in a town without death")
	}
	lists, err := ComposeContent([]Pack{mysteryPack()})
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []string{TownVillage, TownTown} {
		for seed := range int64(6) {
			c := townWith(t, seed, size, 0, -1, lists)
			b := c.town
			g := b.graveyard()
			if g == nil {
				grown := 0
				for n := 1; n <= b.townsfolkCount(); n++ {
					if !b.isChild(b.TownsfolkID(n)) && !b.isStaffMember(b.TownsfolkID(n)) { // The staff have work (staff.go).
						grown++
					}
				}
				if grown > 3 {
					t.Fatal(size, seed, "no graveyard, with", grown, "grown-ups")
				}
				continue // Too few grown-ups to spare one.
			}
			if b.workplaceOf(g.Worker) != g || b.Career(g.Worker) != "sexton at the graveyard" || b.station() == nil {
				t.Fatal("the sexton isn't the graveyard's", b.Career(g.Worker))
			}
			if b.Entities[g.Door].Name != "graveyard gate" || b.cellAt(g.Outside).SpaceID != b.StreetID {
				t.Fatal("no gate on the street", b.Entities[g.Door].Name)
			}
			plan := b.streetPlan(b.streetStations())
			if !slices.ContainsFunc(plan.plots, func(p plot) bool { return p.front == g.Outside && p.along == b.streetEnd() }) {
				t.Fatal("the graveyard isn't at the far end of the street")
			}
			for _, h := range b.Homes {
				if h.Outside.FloorID == g.Outside.FloorID && h.Number > g.Number {
					t.Fatal("a home past the graveyard", h.Number, g.Number)
				}
			}
			b.now = tickAt(1, 23*60)
			if !b.lockedTo(g.Door, b.playerID()) {
				t.Fatal("the gate is open at night")
			}
			b.now = tickAt(1, 12*60)
			if b.lockedTo(g.Door, b.playerID()) {
				t.Fatal("the gate is locked at noon")
			}
			for n := 1; n <= b.townsfolkCount(); n++ {
				for day := int64(1); day <= 3; day++ {
					if place, _, _ := b.outingPlan(b.TownsfolkID(n), day); place == g.FloorID && b.TownsfolkID(n) != g.Worker {
						t.Fatal("an outing to the graveyard")
					}
				}
			}
			if err := b.Validate(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(strings.Join(b.BusinessNames(), ","), "graveyard") {
				t.Fatal(b.BusinessNames())
			}
		}
	}
}
