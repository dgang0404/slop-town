// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A shop closed for good opens again some days on, under a grown-up who had
// no work or fancied a change, and its old keeper is free to look for work
// like anyone.
func TestAClosedShopOpensAgain(t *testing.T) {
	t.Parallel()
	for seed := int64(0); seed < 300; seed++ {
		c := townWith(t, seed, TownVillage, 0, -1, nil)
		b := c.town
		p := b.Purposes[0]
		if p.Kind != purposeDecision || b.handsOn(p) {
			continue
		}
		for _, id := range b.grownTownsfolk() {
			if id != p.Keeper {
				b.noteSway(0, id, swayChange)
			}
		}
		shop := b.workplaceOf(p.Keeper).FloorID
		b.purposeRounds(p.Decides)
		p = b.Purposes[0]
		bz := b.businessOn(shop)
		if !bz.Shut {
			continue // It stayed open after all.
		}
		days := townDay(p.Reopens) - townDay(p.Decides)
		if days < reopenLeast || days > reopenMost {
			t.Fatal(seed, "reopens after", days, "days")
		}
		looked := false
		for d := int64(1); d < 30 && !looked; d++ {
			looked = b.lookingForWork(p.Keeper, tickAt(townDay(p.Decides)+d, 10*60))
		}
		if !looked {
			t.Fatal(seed, "the old keeper never looks for work")
		}
		free := b.freeToTakeOn(p.Keeper)
		b.purposeRounds(p.Reopens - 1)
		if b.Purposes[0].Reopened != "" || !b.businessOn(shop).Shut {
			t.Fatal(seed, "reopened early")
		}
		b.purposeRounds(p.Reopens)
		p, bz = b.Purposes[0], b.businessOn(shop)
		if len(free) == 0 {
			if bz.Shut && p.Reopened == "" && p.Reopens > tickAt(townDay(p.Decides)+int64(days), 0) {
				t.Log(seed, "nobody free: it waits a few days more")
				continue
			}
			t.Fatal(seed, "reopened with nobody free", p)
		}
		noon := tickAt(townDay(p.Reopens)+1, 12*60)
		if bz.Shut || bz.Worker != p.Reopened || p.Reopened == p.Keeper || !slices.Contains(free, p.Reopened) || !b.openAt(bz, noon) || b.workplaceOf(p.Reopened) != bz || b.Entities[p.Reopened].Contract != nil {
			t.Fatal(seed, "not taken on", bz.Shut, bz.Worker, p.Reopened)
		}
		if sign := b.Entities[p.Trace].CloseDetail; strings.Contains(sign, "{") || !strings.Contains(sign, b.Entities[p.Reopened].Name) {
			t.Fatal(seed, sign)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(seed, err)
		}
		return
	}
	t.Fatal("no shop closed for good")
}
