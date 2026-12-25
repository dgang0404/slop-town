// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// bankTown is a large town with its bank open and its teller at the counter.
func bankTown(t *testing.T) (*Coordinator, *Business) {
	t.Helper()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4) // A town with a bank.
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var bank *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == bankKind {
			bank = bz
		}
	}
	if bank == nil {
		t.Skip("no bank in this town")
	}
	at := tickAt(2, 11*60)
	c.clock.tick, b.now = at, at
	moveTo(b, bank.Worker, Placement{Cell: bank.Entry})
	withTraits(b, bank.Worker, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 })
	if !b.shopOpen(bank, at) || !b.staffedNow(bank) {
		t.Fatal("the bank isn't open and staffed at eleven")
	}
	return c, bank
}

// The player puts money in at the bank and takes it out again; the town's
// money total never changes, and savings are kept with the save (bank.go).
func TestSavingAtTheBank(t *testing.T) {
	c, bank := bankTown(t)
	b := c.town
	me := b.playerID()
	moveTo(b, me, Placement{Cell: bank.Entry})
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.Money, e.Savings = false, 0, 100, 0 })
	total := b.moneyTotal()
	if len(b.bankOptions(me)) != 1 {
		t.Fatal("options with nothing saved:", b.bankOptions(me))
	}
	r := c.Submit(me, spatialProposal(c, "bank-1", ActionBank, ActionArgs{Body: "save 60"}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "teller") {
		t.Fatal(r)
	}
	if e := c.town.Entities[me]; e.Money != 40 || e.Savings != 60 || c.town.moneyTotal() != total {
		t.Fatal("after saving:", e.Money, e.Savings)
	}
	moveTo(c.town, bank.Worker, Placement{Cell: bank.Entry}) // Back at the counter, after their turn.
	if r := c.Submit(me, spatialProposal(c, "bank-2", ActionBank, ActionArgs{Body: "take out 100"})); r.Status == "accepted" {
		t.Fatal("took out more than was saved")
	}
	moveTo(c.town, bank.Worker, Placement{Cell: bank.Entry})
	if r := c.Submit(me, spatialProposal(c, "bank-3", ActionBank, ActionArgs{Body: "take out 25"})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if e := c.town.Entities[me]; e.Money != 65 || e.Savings != 35 || c.town.moneyTotal() != total {
		t.Fatal("after taking out:", e.Money, e.Savings)
	}
	if words := c.town.savingsWords(me); len(words) != 1 || !strings.Contains(words[0], "saved at the bank") {
		t.Fatal(words)
	}
	if !restores(t, c.town, c) {
		t.Fatal("not saved")
	}
	// Outside the bank, nothing.
	moveTo(c.town, me, Placement{Cell: c.town.hall().Entry})
	if r := c.Submit(me, spatialProposal(c, "bank-4", ActionBank, ActionArgs{Body: "save 5"})); r.Status == "accepted" {
		t.Fatal("saved away from the bank")
	}
}

// Careful townsfolk save what they don't need to carry; anyone with savings
// who's run short takes some out. The careless don't save.
func TestTownsfolkSaveAndTakeOut(t *testing.T) {
	c, bank := bankTown(t)
	b := c.town
	var careful, careless string
	for _, id := range b.sortedActors() {
		if id == b.playerID() || b.isChild(id) || id == bank.Worker {
			continue
		}
		if careful == "" && b.Entities[id].Careful >= 9 {
			careful = id
		} else if careless == "" && b.Entities[id].Careful <= 3 {
			careless = id
		}
	}
	if careful == "" || careless == "" {
		t.Skip("no careful or careless townsperson")
	}
	withTraits(b, careful, func(e *SpatialEntity) { e.Money, e.Asleep, e.WakeAt = 500, false, 0 })
	withTraits(b, careless, func(e *SpatialEntity) { e.Money = 500 })
	saveDay := int64(-1)
	for d := int64(1); d < 10 && saveDay < 0; d++ {
		if b.bankNeed(careful, d) == "save" {
			saveDay = d
		}
		if b.bankNeed(careless, d) != "" {
			t.Fatal("a careless townsperson saved")
		}
	}
	if saveDay < 0 {
		t.Fatal("a careful townsperson never saved")
	}
	moveTo(b, careful, Placement{Cell: bank.Entry})
	at := tickAt(saveDay, 11*60)
	c.clock.tick, b.now = at, at
	moveTo(b, bank.Worker, Placement{Cell: bank.Entry})
	total := b.moneyTotal()
	act := func(p Proposal) spatialEffect {
		p.Scope = Scope{"town", "main"}
		effect, fail := b.resolveSpatial(careful, p)
		if fail != nil {
			t.Fatal(fail.message)
		}
		e := effect.entity
		b.banked(Event{Kind: effect.kind, ActorID: careful, Payload: effect.payload}, &e)
		b.Entities[careful] = e
		return effect
	}
	if _, ok := b.bankTurn(careful, b.Entities[careful], bank.FloorID, at, act); !ok {
		t.Fatal("no turn at the bank", b.shopOpen(bank, at), b.staffedNow(bank), b.bankHere(careful) != nil)
	}
	e := b.Entities[careful]
	if e.Savings == 0 || e.Money >= 500 || b.moneyTotal() != total {
		t.Fatal("didn't save", e.Money, e.Savings)
	}
	// Short now, with savings: they take some out.
	withTraits(b, careful, func(e *SpatialEntity) { e.Money = 0 })
	if b.bankNeed(careful, saveDay) != "take out" {
		t.Fatal("short with savings, and not taking any out")
	}
	if _, ok := b.bankTurn(careful, b.Entities[careful], bank.FloorID, at, act); !ok || b.Entities[careful].Money == 0 {
		t.Fatal("didn't take any out")
	}
}
