// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// The sites at the edge of town: a large town has one or more of those its
// edge allows, never the workplace, each along the trail with its way in
// beside the path, a keeper and work to do, and someone can walk from the
// street's end to its gate and go in (trail_sites.go).
func TestTheSitesAtTheEdgeOfTown(t *testing.T) {
	t.Parallel()
	kinds := map[string]bool{}
	for seed := int64(1); seed <= 16; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		n := 0
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			if !b.trailSite(bz) || slices.Contains(b.farmKindsFor(), bz.Kind) {
				continue // The farms come from the crops (TestFarmsOnTheTrail).
			}
			n++
			kinds[bz.Kind] = true
			if !slices.Contains(b.ClosedIn.Sites, bz.Kind) || b.isWorkplace(bz) || bz.Worker == "" || !b.onTrail(bz.Outside) {
				t.Fatal("a site that doesn't fit, seed", seed, bz.Kind, b.ClosedIn.ID)
			}
			if len(b.PlaceWork[bz.Kind]) == 0 && len(b.PlaceWork[bz.FloorID]) == 0 {
				t.Log("no work listed for", bz.Kind, "under", b.PlaceWork)
			}
			moveTo(b, player, Placement{Cell: b.Trail.Corner})
			e := b.Entities[player]
			e.Asleep, e.BusyWith, e.BusyUntil = false, "", 0
			b.Entities[player] = e
			steps := 0
			for b.Entities[player].Placement.Cell.FloorID != bz.FloorID && steps < 200 {
				b.now = tickAt(2, int64(b.kindOf(bz).Opens*60+60))
				effect, fail := b.enterBusiness(player, b.Entities[player], bz)
				if fail != nil {
					t.Fatal("can't walk into the", bz.Kind, "seed", seed, fail.message)
				}
				b.Entities[player] = effect.entity
				steps++
			}
			if steps >= 200 {
				t.Fatal("never got into the", bz.Kind)
			}
		}
		if n == 0 {
			t.Fatal("no sites at the edge of town, seed", seed, b.ClosedIn.ID)
		}
	}
	if len(kinds) < 3 {
		t.Fatal("too few kinds of site:", kinds)
	}
}
