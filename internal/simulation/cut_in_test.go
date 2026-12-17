// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// An irritated speaker is a step harder to cut in on.
func TestIrritationHoldsTheFloor(t *testing.T) {
	t.Parallel()
	const player, clerk = "town/player", "town/clerk"
	c := fullFeelingsTown(t, 42)
	b := c.town
	circle := []string{"town/guest", clerk, player}
	count := func() (n int) {
		for tick := int64(1); tick <= 2000; tick++ {
			b.now = tick
			if b.cutInLands(player, clerk, circle) {
				n++
			}
		}
		return n
	}
	calm := count()
	e := b.Entities[clerk]
	e.Irritated, e.IrritatedFade = 1, 6*60
	b.Entities[clerk] = e
	if cross := count(); cross >= calm {
		t.Fatal(cross, calm)
	}
}
