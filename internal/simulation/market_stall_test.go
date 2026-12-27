// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A stall for the day: paid for, filled, sold from by a check that a low
// price helps, and what's left taken back. The money only goes round.
func TestAStallAtTheMarket(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	hall := b.market()
	day := int64(2)
	for !b.marketDay(day) {
		day++
	}
	b.now = tickAt(day, 11*60)
	c.clock.tick = b.now
	me := b.playerID()
	put := func(id string, at CellPosition) {
		e := b.Entities[id]
		e.Placement, e.Seated, e.BusyWith, e.BusyUntil, e.Asleep, e.WakeAt, e.StallDay = Placement{Cell: at}, false, "", 0, false, 0, 0
		b.Entities[id] = e
	}
	counter := b.counterOf(hall)
	put(me, counter)
	put(hall.Worker, counter)
	rich := b.Entities[me]
	rich.Money = 50
	b.Entities[me] = rich
	total := b.moneyTotal()
	submit := func(name string, action ActionKind, args ActionArgs) Result {
		t.Helper()
		r := c.Submit("town/player", spatialProposal(c, name, action, args))
		if strings.ContainsAny(r.Message, "{}|") {
			t.Fatal("unfilled:", r.Message)
		}
		return r
	}
	mug := b.WorldID + "/test-mug"
	b.Entities[mug] = SpatialEntity{Name: "glazed mug", Kind: Item, Portable: true, Placement: Placement{HolderID: me}}
	if r := submit("early", ActionStallPut, ActionArgs{Target: mug}); r.Status == "accepted" {
		t.Error("sold without a stall")
	}
	r := submit("rent", ActionStall, ActionArgs{})
	b = c.town
	if r.Status != "accepted" || !b.hasStall(me, b.now) || b.Entities[me].Money != 50-b.stallCost() || b.moneyTotal() != total {
		t.Fatal(r.Status, r.Message, b.Stalls, b.Entities[me].Money)
	}
	t.Log(r.Message)
	if r := submit("again", ActionStall, ActionArgs{}); r.Status == "accepted" {
		t.Error("two stalls")
	}
	r = submit("put", ActionStallPut, ActionArgs{Target: mug, Body: stallDear})
	b = c.town
	if r.Status != "accepted" || b.Entities[mug].OnStall != me || b.Entities[mug].Asking <= b.fairPrice("glazed mug") {
		t.Fatal(r.Status, r.Message, b.Entities[mug])
	}
	t.Log(r.Message, "|", strings.Join(b.stallLines(me, b.now), " | "))
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	r = submit("back", ActionTake, ActionArgs{Target: mug})
	b = c.town
	if r.Status != "accepted" || b.Entities[mug].OnStall != "" || b.Entities[mug].Placement.HolderID != me || b.Validate() != nil {
		t.Fatal("not taken back:", r.Status, r.Message, b.Validate())
	}

	// Cheaper sells oftener, and so does somebody charming who's there.
	var people []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && !b.employedAt(hall, id) {
			people = append(people, id)
		}
	}
	sells := func(how string, there bool) (n int) {
		if there {
			put(me, counter)
		} else {
			put(me, hall.Outside)
		}
		item := SpatialEntity{Name: "glazed mug", Kind: Item, OnStall: me, Asking: b.stallPrice("glazed mug", how)}
		for _, id := range people {
			for d := int64(0); d < 5; d++ {
				if b.wantsFromStall(id, item, tickAt(day, 11*60)+d*minutesPerDay) {
					n++
				}
			}
		}
		return n
	}
	cheap, fair, dear, away := sells(stallCheap, true), sells("", true), sells(stallDear, true), sells("", false)
	t.Log("of", 5*len(people), "looks: cheap", cheap, "fair", fair, "dear", dear, "fair with the keeper minding it", away)
	if cheap <= fair || fair <= dear || dear == 0 || away >= fair {
		t.Error("the price or the seller makes no odds")
	}

	// A crowd goes past.
	put(me, counter)
	var out []string
	for i := range 6 {
		id := fmt.Sprintf("%s/test-jar-%d", b.WorldID, i)
		b.Entities[id] = SpatialEntity{Name: "clay jar", Kind: Item, Portable: true, OnStall: me, Asking: 1, Placement: Placement{Cell: counter}}
		out = append(out, id)
	}
	for _, id := range people[:30] {
		put(id, counter)
	}
	total = b.moneyTotal()
	before := *b
	for range 60 {
		b.stallRounds(b.now)
		b.now++
	}
	s := b.Stalls[me]
	gone := 0
	for _, id := range out {
		if b.Entities[id].Gone {
			gone++
		}
	}
	line := b.stallSold(&before, me)
	t.Log("sold", s.Sold, "took", s.Took, line, "|", strings.Join(b.stallLines(me, b.now), " | "))
	if s.Sold == 0 || s.Sold != gone || b.moneyTotal() != total || line == "" || strings.ContainsAny(line, "{}") {
		t.Error("sold", s.Sold, "gone", gone, "money", total, b.moneyTotal(), line)
	}

	// Somebody else's stall: theirs to be paid for, not to be taken.
	seller := people[0]
	b.keepStall(seller, MarketStall{Day: townDay(b.now)})
	pear := b.WorldID + "/test-pears"
	b.Entities[pear] = SpatialEntity{Name: "bag of pears", Kind: Item, Portable: true, Food: true, OnStall: seller, Asking: 2, Placement: Placement{Cell: counter}}
	b.makeGone(mug) // Both hands free.
	had, theirs := b.Entities[me].Money, b.Entities[seller].Money
	if _, no := b.planStallBuy(seller, b.Entities[seller], pear); no == nil {
		t.Error("bought their own")
	}
	effect, no := b.planStallBuy(me, b.Entities[me], pear)
	if no != nil {
		t.Fatal(no)
	}
	b.Entities[pear] = effect.entity
	b.stallEvent(Event{Kind: effect.kind, ActorID: me, Tick: b.now, Payload: effect.payload})
	if b.Entities[me].Money != had-2 || b.Entities[seller].Money <= theirs || b.moneyTotal() != total || b.Entities[pear].Placement.HolderID != me {
		t.Error("buying from a stall", had, b.Entities[me].Money, theirs, b.Entities[seller].Money, b.moneyTotal(), total)
	}
}

// On market day, somebody who grows things takes some to market, rents a
// stall, puts them out and stays by them.
func TestTownsfolkTakeStalls(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	day := int64(2)
	for !b.marketDay(day) {
		day++
	}
	hall, seller := b.market(), ""
	var set int64
	for _, id := range b.sortedActors() {
		home := b.homeOf(id)
		sets := int64(b.numberOf(fmt.Sprintf("%s/%d", id, day), stallSetsOff))
		if b.isTownsfolk(id) && !b.isChild(id) && home != nil && b.larderOn(home.FloorID) != "" && !b.employedAt(hall, id) && !(b.worksShifts(id) && !b.offWork(id, day)) &&
			b.check("market/stall/brings/"+id, uint64(day), b.numberOf(id, stallSeller), modifier(b.Entities[id].Outgoing), modifier(b.Entities[id].Careful)) {
			seller, set = id, sets
			break
		}
	}
	if seller == "" {
		t.Fatal("nobody would bring anything")
	}
	b.now = tickAt(day, set)
	bag := fmt.Sprintf("%splot-%s-1-1", b.worldPrefix(), strings.TrimPrefix(seller, ""))
	bag = b.worldPrefix() + "plot-" + strings.ReplaceAll(seller, "/", "%2F") + "-1-1"
	b.Entities[bag] = SpatialEntity{Name: "bag of carrots", Kind: Item, Portable: true, Food: true, Placement: Placement{HolderID: b.larderOn(b.homeOf(seller).FloorID)}}
	e := b.Entities[seller]
	e.Placement, e.Seated, e.BusyWith, e.BusyUntil, e.Asleep, e.WakeAt, e.Money = Placement{Cell: b.homeOf(seller).Entry}, false, "", 0, false, 0, 50
	e.Hungry = false
	b.Entities[seller] = e
	for _, id := range []string{hall.Worker} {
		w := b.Entities[id]
		w.Placement, w.Asleep, w.BusyWith, w.BusyUntil = Placement{Cell: b.counterOf(hall)}, false, "", 0
		b.Entities[id] = w
	}
	var did []ActionKind
	act := func(p Proposal) spatialEffect {
		if !slices.Contains(did, p.Action) {
			did = append(did, p.Action)
		}
		who := b.Entities[seller]
		switch p.Action {
		case ActionGoInto:
			who.Placement = Placement{Cell: b.counterOf(hall)}
			b.Entities[seller] = who
		case ActionStall:
			effect, no := b.planStall(seller, who)
			if no != nil {
				t.Fatal(no)
			}
			b.stallEvent(Event{Kind: effect.kind, ActorID: seller, Tick: b.now, Payload: effect.payload})
		case ActionStallPut:
			effect, no := b.planStallPut(seller, p.Args.Target, p.Args.Body)
			if no != nil {
				t.Fatal(no)
			}
			b.Entities[p.Args.Target] = effect.entity
		case ActionGoOut:
			who.Placement = Placement{Cell: hall.Outside}
			b.Entities[seller] = who
		}
		return spatialEffect{}
	}
	seen := ""
	for range 300 {
		if _, ok := b.stallTurn(seller, b.Entities[seller], b.now, act); !ok {
			break
		}
		if b.Entities[bag].OnStall == seller {
			seen = strings.Join(b.stallLines(hall.Worker, b.now), " | ")
		}
		if err := b.validStalls(); err != nil {
			t.Fatal(err)
		}
		b.now++
	}
	t.Log(did, seen)
	if want := []ActionKind{ActionGoInto, ActionStall, ActionStallPut, ActionGoOut}; !slices.Equal(did, want) {
		t.Error("did", did)
	}
	if !strings.Contains(seen, "bag of carrots") || b.Entities[seller].StallUntil != 0 || len(b.onStall(seller)) != 0 {
		t.Error("seen:", seen, "until", b.Entities[seller].StallUntil)
	}
}
