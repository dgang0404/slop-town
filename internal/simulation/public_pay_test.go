// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The council's budget pays the staff of the places the town keeps, and the
// undertaker's for each funeral (public_pay.go).
func TestTheCouncilPaysPublicWorkersAndFunerals(t *testing.T) {
	content, err := ComposeContent([]Pack{mysteryPack()}) // Death, and so the undertaker's.
	if err != nil {
		t.Fatal(err)
	}
	c, err := fullTown(TownSetup{Town: TownLarge, Content: content}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	if b.budget() == nil || b.publicPlace("undertaker") == nil {
		t.Fatal("no council or no undertaker's")
	}
	total := b.moneyTotal()
	var kept, shop *Business
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if kept == nil && b.townKept(bz) && !b.isHall(bz) {
			kept = bz
		}
		if shop == nil && !b.notShop(bz) {
			shop = bz
		}
	}
	if kept == nil || shop == nil {
		t.Fatal("no public place or no shop")
	}
	if b.wageFund(kept) != b.budget() || b.wageFund(shop) != &shop.Money {
		t.Fatal("wages from the wrong fund")
	}
	worker := kept.Worker
	had, budget := b.Entities[worker].Money, *b.budget()
	b.pay(worker, b.wageFund(kept), 40)
	if b.Entities[worker].Money != had+40 || *b.budget() != budget-40 {
		t.Fatal("a public worker's wage wasn't paid in full from the budget")
	}
	u := b.publicPlace("undertaker")
	uHad, budget := u.Money, *b.budget()
	b.payFuneral()
	fee := u.Money - uHad
	if fee < b.coins(30) || fee > b.coins(60) || *b.budget() != budget-fee {
		t.Fatal("the funeral's fee:", fee)
	}
	if !strings.Contains(b.funeralPaidWords(), "council pays") {
		t.Fatal("the notice doesn't say the council pays")
	}
	if b.moneyTotal() != total {
		t.Fatal("money made or lost")
	}
}
