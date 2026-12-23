// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A small village whose workplace needs many hands still gets made: the law
// takes only the grown-ups the workplace's posts leave over (seed 217's
// village of 7 with a builder's yard of 5 posts, 23 December 2026).
func TestASmallVillageStaffsItsWorkplaceBeforeTheLaw(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{217, 218, 219} {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
	}
}
