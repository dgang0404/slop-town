// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// People tip whoever serves them, some and not others; nobody twice in a day; and no money
// comes from nowhere.
func TestTipsAtWork(t *testing.T) {
	t.Parallel()
	c := townForTimeOff(t, RealSeason, 7)
	b := c.town
	me := b.playerID()
	i := slices.IndexFunc(b.Businesses, func(z Business) bool {
		return slices.Contains(tipKinds, z.Kind) && !b.isWorkplace(&z) && z.Worker != ""
	})
	if i < 0 {
		t.Fatal("nowhere to tip")
	}
	bz := &b.Businesses[i]
	worker := bz.Worker
	day := int64(1)
	for ; ; day++ {
		if b.now = tickAt(day, 12*60); !b.offWork(worker, day) {
			break
		}
	}
	_, _, start, _, _ := b.workShiftOf(worker)
	b.now = tickAt(day, start+1)
	b.now += regularEvery - b.now%regularEvery
	in := func(id string) {
		e := b.Entities[id]
		e.Asleep, e.BusyWith, e.WalkWith, e.Placement = false, "", nil, Placement{Cell: bz.Entry}
		b.Entities[id] = e
	}
	in(worker)
	in(me)
	customers := 0
	for n := 1; n <= b.townsfolkCount() && customers < 40; n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && !b.employedAt(bz, id) {
			in(id)
			e := b.Entities[id]
			e.Money += b.moneyKeptBack(id) * 2
			b.Entities[id] = e
			customers++
		}
	}
	if b.servesForTips(worker) == nil {
		t.Fatal("nobody's serving at the", bz.Kind)
	}
	total, had := b.moneyTotal(), b.Entities[worker].Money
	b.tipsAt(b.now)
	first := b.Entities[worker].Money - had
	b.tipsAt(b.now + regularEvery)
	if first <= 0 || b.Entities[worker].Money-had != first || b.Entities[worker].Tips.Sum != first || b.moneyTotal() != total {
		t.Fatal("tips", first, b.Entities[worker].Money-had, b.Entities[worker].Tips, b.moneyTotal()-total)
	}
	t.Log(bz.Kind, customers, "customers left", b.amount(first))

	// The player tips them too, once.
	e := b.Entities[me]
	e.Money = b.coins(20)
	b.Entities[me] = e
	if !b.canTip(me, worker) {
		t.Fatal("the player can't tip")
	}
	effect, no := b.planTip(me, e, worker, "2")
	if no != nil {
		t.Fatal(no.message)
	}
	b.tipped(Event{Kind: effect.kind, ActorID: me, Tick: b.now, Payload: effect.payload})
	if b.Entities[me].Money != b.coins(18) || b.Entities[worker].Tips.Sum <= first || b.canTip(me, worker) {
		t.Fatal("the player's tip", b.Entities[me].Money, b.Entities[worker].Tips)
	}
	if line := b.tipWorkLine(worker, Event{Kind: workerTipped, ActorID: me, Payload: EventPayload{Target: worker, Delta: 2}}); line == "" || strings.ContainsAny(line, "{}") {
		t.Fatal(line)
	}
}
