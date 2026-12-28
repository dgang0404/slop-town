// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// The new places get their deliveries, where the town has a supplier for
// them, and a place the town keeps pays for one from the council's budget
// (supply_chains.go, public_pay.go).
func TestTheNewPlacesDeliveries(t *testing.T) {
	content, err := ComposeContent([]Pack{mysteryPack()}) // With the undertaker's.
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for seed := int64(1); seed <= 12; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge, Content: content}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		for i := range b.Businesses {
			bz := &b.Businesses[i]
			switch bz.Kind {
			case "fire-station", "builders-yard", "undertaker", hallKindID:
			default:
				continue
			}
			from, goods, ok := b.supplierOf(bz)
			if !ok {
				continue
			}
			found[bz.Kind] = true
			if goods == "" || from.floor == "" {
				t.Fatal("a delivery with no goods or no supplier for", bz.Kind)
			}
			if b.townKept(bz) && b.budget() != nil {
				total, budget, own := b.moneyTotal(), *b.budget(), bz.Money
				b.restock(bz, 2, Delivery{}, 0)
				if b.isHall(bz) {
					own = bz.Money // The hall's money is the budget.
				}
				if *b.budget() >= budget || bz.Money != own || b.moneyTotal() != total {
					t.Fatal("a public place's delivery wasn't paid from the budget:", bz.Kind)
				}
			}
		}
	}
	for _, kind := range []string{"fire-station", "undertaker", hallKindID} {
		if !found[kind] {
			t.Error("no town gave a delivery to the", kind)
		}
	}
}
