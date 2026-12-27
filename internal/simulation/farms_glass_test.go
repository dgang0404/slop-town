// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// TestTheGreenhouseFillsAGap: on days the farm or orchard has nothing ripe
// or in store for a shop, the greenhouse sends it something it would sell,
// and never otherwise (farms.go).
func TestTheGreenhouseFillsAGap(t *testing.T) {
	t.Parallel()
	filled, shops := 0, 0
	for seed := int64(1); seed <= 12; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		for day := int64(1); day <= 4*daysPerSeason; day++ {
			for _, ch := range b.supplyChainsOn(day) {
				usual, _, _ := b.supplierOf(ch.customer)
				if !farmSource(usual.kind) {
					continue
				}
				shops++
				_, ripe := b.cropDelivery(usual.kind, ch.customer.Kind, day)
				if under := ch.supplier.kind == greenhouseKind; under && ripe {
					t.Error(seed, day, "from under glass with something ripe")
				} else if under {
					filled++
					if ch.goods == "" || len(ch.supplier.carriers) == 0 {
						t.Error(seed, day, ch.goods, "nobody to carry it")
					}
				}
			}
		}
	}
	t.Log(filled, "of", shops, "farm deliveries came from under glass")
	if filled == 0 {
		t.Error("the greenhouse never sent anything")
	}
}
