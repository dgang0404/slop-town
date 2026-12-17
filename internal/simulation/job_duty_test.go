// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func TestBusinessPracticeNeedsStaffedEntrance(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, 1, nil).town
	shop := &b.Businesses[0]
	worker := shop.Worker
	tick := int64(b.kindOf(shop).Opens*60 - dayStartMinute + 1)
	moveTo(b, worker, Placement{Cell: shop.Entry})
	b.workPractice(tick)
	if b.Entities[worker].CharmTick != tick {
		t.Fatal("shop entrance duty did not train its assigned worker")
	}
	delete(b.Entities, shop.Door)
	b.workPractice(tick + minutesPerDay)
	if b.Entities[worker].CharmTick != tick {
		t.Fatal("worker practiced without the entrance")
	}
}
