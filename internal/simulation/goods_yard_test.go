// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestEveryBigTownHasAGoodsYard: one, on the street, kept by a dispatcher
// with carters to send, never the player's workplace; a village has none.
func TestEveryBigTownHasAGoodsYard(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 6; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		yard := b.goodsYard()
		if yard == nil || yard.Worker == "" || len(yard.Helpers) == 0 || b.isWorkplace(yard) || b.onTrail(yard.Outside) {
			t.Fatal("seed", seed, yard)
		}
		if line := b.fieldLine(yard, 1); !strings.Contains(line, "board") {
			t.Fatal("no board:", line)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	if townOf(t, 42, TownVillage, 0, nil).town.goodsYard() != nil {
		t.Fatal("a village has a goods yard")
	}
}

// TestTheYardSendsItsCarters finds big towns whose first day has a round held
// up, or a shop whose supplier runs short, with a carter on shift, and plays
// the morning: the carter goes for it, takes it to the shop, and it's taken
// in there. The yard says so, and no money is made or lost by it.
func TestTheYardSendsItsCarters(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{breakLate, breakShort} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			played := 0
			for seed := int64(8); seed <= 160 && played < 4; seed++ {
				c := townWith(t, seed, TownLarge, 0, -1, nil)
				if !yardNeeded(c.town, kind) {
					continue
				}
				played++
				t.Log("playing seed", seed)
				if yardBrings(t, c, kind) {
					t.Log("seed", seed)
					return
				}
			}
			t.Fatal("never brought in, in", played, "towns that needed it")
		})
	}
}

// yardNeeded reports whether the first day has a break of this kind the
// yard could see to, with a carter on shift at its time.
func yardNeeded(b *Town, kind string) bool {
	yard, saved := b.goodsYard(), b.now
	defer func() { b.now = saved }()
	for _, ch := range b.supplyChainsOn(1) {
		b.now = tickAt(1, ch.expected)
		if ch.broken != kind || yard == nil || ch.expected >= 14*60 || !slices.ContainsFunc(yard.Helpers, func(id string) bool {
			start, end := b.shiftOf(yard, id)
			return ch.expected > start+30 && ch.expected < end-30 && !b.offWork(id, 1)
		}) {
			continue
		}
		if _, _, ok := b.spareFrom(ch, 1); ok || kind == breakLate {
			return true
		}
	}
	return false
}

// yardBrings plays the day until a delivery the yard sent for is taken in.
func yardBrings(t *testing.T, c *Coordinator, kind string) bool {
	const player = "town/player"
	total, said := c.town.moneyTotal(), false
	until := map[string]Delivery{}
	for i := 0; c.town.ClockMinute(c.clock.Tick()) < 18*60; i++ {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("w-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		b := c.town
		yard := b.goodsYard()
		for _, d := range b.Deliveries {
			if d.Helper == "" || !b.worksThere(d.Helper, yard) || (d.From != "") != (kind == breakShort) {
				continue
			}
			until[d.Item] = d
			if !said {
				said = true
				b.now = c.clock.Tick()
				first := b.lateRound(yard)
				words, _ := b.shortageWords(yard.Worker)
				t.Log(words, "|", b.yardBoard(yard))
				if name := b.Entities[first.Item].Name; !strings.Contains(b.yardBoard(yard), name) || !strings.Contains(words, name) {
					t.Fatal("the yard doesn't say so")
				}
			}
		}
		for item, d := range until {
			if !b.Entities[item].Gone {
				continue
			}
			delete(until, item)
			if b.now > d.Until || slices.ContainsFunc(b.Shortages, func(s Shortage) bool { return s.Floor == d.To && !s.Short }) {
				continue // Not there in time.
			}
			if got := b.moneyTotal(); got != total {
				t.Fatal("money went from", total, "to", got)
			}
			if !restores(t, b, c) {
				t.Fatal("doesn't restore:", b.Validate())
			}
			return true
		}
	}
	return false
}

// TestTheDispatcherGivesARound: asked if they can be helped, a dispatcher
// with a late round and nobody to send gives it to someone they trust, and
// says nothing of it to a stranger.
func TestTheDispatcherGivesARound(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	day, player := int64(3), b.playerID()
	yard, from := b.goodsYard(), (*Business)(nil)
	var chain supplyChain
	for _, ch := range b.supplyChainsOn(day) {
		if s := b.businessOn(ch.supplier.floor); s != nil && ch.customer.Kind != workplaceSource {
			chain, from = ch, s
			break
		}
	}
	if from == nil {
		t.Fatal("no chain")
	}
	b.now = tickAt(day, 11*60)
	b.Entities[yard.Worker] = func(e SpatialEntity) SpatialEntity {
		e.Asleep, e.WakeAt = false, 0
		return e
	}(b.Entities[yard.Worker])
	for d := day; b.offWork(yard.Worker, day); d++ {
		day, b.now = d, tickAt(d, 11*60)
	}
	moveTo(b, yard.Worker, Placement{Cell: yard.Entry})
	moveTo(b, player, Placement{Cell: yard.Entry})
	const item = "town/delivery-test"
	b.Entities[item] = SpatialEntity{Name: chain.goods, Kind: Item, Portable: true, Placement: Placement{Cell: from.Entry}}
	b.Deliveries = []Delivery{{Item: item, Carrier: chain.carrier, To: chain.customer.FloorID, Until: b.now + 300, Waiting: true}}
	q := Quest{ID: deliveryRequestID(chain.customer.FloorID, day), Giver: chain.customer.Worker, Want: deliveryWant + chain.goods, Day: day, From: from.FloorID}
	b.Quests = append(b.Quests, q)

	if words, ok := b.yardWords(yard.Worker); !ok || !strings.Contains(words, "nobody to send") {
		t.Fatal(words)
	}
	if words, _ := b.yardAsk(player, yard.Worker); words != "" {
		t.Fatal("a stranger was given it:", words)
	}
	withTraits(b, yard.Worker, func(e *SpatialEntity) { e.Trust = map[string]int{player: trustedLevel} })
	words, id := b.helpReply(player, yard.Worker)
	if id != q.ID || !strings.Contains(words, chain.goods) || !strings.Contains(words, "take it round") {
		t.Fatal(words, id)
	}
	b.Deliveries[0].Helper = yard.Helpers[0]
	if words, _ := b.yardAsk(player, yard.Worker); words != "" {
		t.Fatal("given twice:", words)
	}
}
