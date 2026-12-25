// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A share of every wage and sale goes to the council's budget, and the
// town's money only goes round (taxes.go).
func TestTaxesFillTheBudget(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	budget := b.budget()
	if budget == nil || b.taxRate() < taxLeast || b.taxRate() > taxMost {
		t.Fatal("no budget, or a rate out of range:", b.taxRate())
	}
	var shop *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; !b.isHall(bz) && !b.isWorkplace(bz) && bz.Money > 1000 {
			shop = bz
			break
		}
	}
	if shop == nil {
		t.Fatal("no shop with money")
	}
	worker := b.TownsfolkID(1)
	total, before, had := b.moneyTotal(), *budget, b.Entities[worker].Money
	b.pay(worker, &shop.Money, 100)
	tax := b.taxOn(100)
	if *budget != before+tax || b.Entities[worker].Money != had+100-tax || b.moneyTotal() != total {
		t.Fatal("wage tax: budget", *budget-before, "worker", b.Entities[worker].Money-had, "want tax", tax)
	}
	shopHad := shop.Money
	b.takeSale(shop, 50)
	if shop.Money != shopHad+50-b.taxOn(50) || *budget != before+tax+b.taxOn(50) {
		t.Fatal("sales tax")
	}
	// The council pays its own clerk without taxing itself.
	clerkHad, budgetHad := b.Entities[worker].Money, *budget
	b.pay(worker, budget, 40)
	if b.Entities[worker].Money != clerkHad+40 || *budget != budgetHad-40 {
		t.Fatal("the council taxed its own pay")
	}
	// A vote moves the rate, within its bounds.
	x, ok := CouncilMatter{}, false
	for day := int64(1); day < 60 && !ok; day++ {
		x, ok = b.taxMatter(day)
	}
	if !ok || x.Kind != "taxes" || b.matterWords(x) == "" {
		t.Fatal("no meeting ever takes up taxes")
	}
}
