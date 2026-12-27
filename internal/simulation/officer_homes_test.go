// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// Whoever's of the law lives somewhere, like anybody else.
func TestOfficersHaveHomes(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{1, 7, 42} {
		for _, size := range []string{TownVillage, TownTown, TownLarge} {
			b := townWith(t, seed, size, 0, -1, nil).town
			n := 0
			for _, id := range b.sortedActors() {
				if !b.isOfficer(id) {
					continue
				}
				n++
				h := b.homeOf(id)
				if h == nil || h.Vacant || !slices.Contains(h.household(), id) {
					t.Error(seed, size, id, "has no home")
				}
			}
			t.Log(seed, size, "officers", n, "with a home each")
			if n == 0 {
				t.Error("no law")
			}
		}
	}
}
