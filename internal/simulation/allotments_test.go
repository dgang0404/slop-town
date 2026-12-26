// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// TestTheAllotments (allotments, docs/plans/growing.md): every big town
// has allotments on its street, kept by someone, never the player's
// workplace nor on the trail, and the save stays valid.
func TestTheAllotments(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 4; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		found := 0
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			if bz.Kind != allotmentsKind {
				continue
			}
			found++
			if bz.Worker == "" || b.isWorkplace(bz) || b.trailSite(bz) || b.onTrail(bz.Outside) || b.Entities[bz.Door].Name == "" {
				t.Fatal("seed", seed, "allotments not kept on the street:", bz.Worker, bz.Outside, b.Entities[bz.Door].Name)
			}
		}
		if found != 1 {
			t.Fatal("seed", seed, "has", found, "allotments")
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}
