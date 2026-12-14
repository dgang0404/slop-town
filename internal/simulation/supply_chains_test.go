// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// TestBusinessesSupplyEachOther plays a working day in a large town and
// checks the first supply chain (docs/plans/supply-chains.md): each delivery
// sets off from its supplier in a helper's hands, is carried to the business
// it's for and handed to someone who works there, then leaves the world.
// Villages have no chains.
func TestBusinessesSupplyEachOther(t *testing.T) {
	if b := townOf(t, 42, TownVillage, 0, nil).town; b.hasSupplyChains() || len(b.supplyChainsOn(1)) != 0 {
		t.Fatal("a village has supply chains")
	}
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	chains := c.town.supplyChainsOn(1)
	if len(chains) < 3 {
		t.Fatalf("only %d supply chains in a large town", len(chains))
	}
	for _, ch := range chains {
		if ch.supplier.floor == ch.customer.FloorID || !slices.Contains(ch.supplier.carriers, ch.carrier) {
			t.Fatalf("%s carries for %s but doesn't work there", ch.carrier, ch.supplier.kind)
		}
		t.Logf("%s → %s: %s, carried by %s at %02d:%02d", ch.supplier.kind, ch.customer.Kind, ch.goods, c.town.Entities[ch.carrier].Name, ch.minute/60, ch.minute%60)
	}
	// A delivery gone before its last tick was taken in: one not handed over
	// in time only goes after it.
	until, handed := map[string]int64{}, map[string]bool{}
	for minute := range 12 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("p-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		b := c.town
		for _, d := range b.Deliveries {
			until[d.Item] = d.Until
			if b.Entities[d.Item].Placement.HolderID != d.Carrier {
				t.Fatalf("%s isn't carrying the %s", d.Carrier, b.Entities[d.Item].Name)
			}
		}
		for item, last := range until {
			if b.Entities[item].Gone && !handed[item] && b.now <= last {
				handed[item] = true
			}
		}
	}
	b := c.town
	if len(until) == 0 {
		t.Fatal("no delivery set off all day")
	}
	t.Logf("%d deliveries set off by 19:00, %d handed over, %d still under way", len(until), len(handed), len(b.Deliveries))
	if len(handed) == 0 {
		t.Fatal("no delivery was handed over")
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore:", b.Validate())
	}
}
