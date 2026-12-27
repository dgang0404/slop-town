// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// TestTheAllotments (allotments, docs/plans/growing.md): every big town
// has allotments and a greenhouse on its street, each kept by someone, never the player's
// workplace nor on the trail, and the save stays valid.
func TestTheAllotments(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 4; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		found := map[string]int{}
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			if !ownPlotKind(bz.Kind) {
				continue
			}
			found[bz.Kind]++
			if bz.Worker == "" || b.isWorkplace(bz) || b.trailSite(bz) || b.onTrail(bz.Outside) || b.Entities[bz.Door].Name == "" {
				t.Fatal("seed", seed, bz.Kind, "not kept on the street:", bz.Worker, bz.Outside, b.Entities[bz.Door].Name)
			}
		}
		if found[allotmentsKind] != 1 || found[greenhouseKind] != 1 {
			t.Fatal("seed", seed, "has", found)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}
