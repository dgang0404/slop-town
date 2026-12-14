// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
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

// TestSupplyChainsBreak finds large towns whose first day has each kind of
// break (docs/plans/supply-chains.md, step 2), plays the working day, and
// checks it: a source that ran short sends nothing, and says so; a held-up
// carrier sets off late; a dropped delivery lies in the street, off its
// carrier's hands. Each time, the business that went without knows only
// that it never came. A dropped delivery brought in by someone else is
// taken in like any other.
func TestSupplyChainsBreak(t *testing.T) {
	found := map[string]bool{}
	for seed := int64(1); seed <= 60 && len(found) < 3; seed++ {
		c := townWith(t, seed, TownLarge, 0, -1, nil)
		var chain supplyChain
		for _, ch := range c.town.supplyChainsOn(1) {
			if ch.broken != "" && !found[ch.broken] && ch.minute < 14*60 {
				chain = ch
				break
			}
		}
		if chain.broken == "" {
			continue
		}
		found[chain.broken] = true
		to := chain.customer.FloorID
		id := "town/delivery-1-" + url.PathEscape(to)
		var setOff int64
		dropped := false
		for minute := int64(0); ; minute++ {
			if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("p-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(minute, r)
			}
			b, now := c.town, c.town.ClockMinute(c.clock.Tick())
			if _, ok := b.Entities[id]; ok && setOff == 0 {
				setOff = now
			}
			if item := b.Entities[id]; item.Kind == Item && !item.Gone && item.Placement.HolderID == "" {
				dropped = true
				if b.Entities[chain.carrier].Carrying != "" {
					t.Fatal("the carrier still has a dropped delivery")
				}
			}
			if now > chain.until {
				break
			}
		}
		b := c.town
		b.now = c.clock.Tick() // As in a conversation.
		t.Logf("seed %d: %s, %s from %s to %s, set off at %d (planned %d)", seed, chain.broken, chain.goods, chain.supplier.kind, chain.customer.Kind, setOff, chain.minute)
		switch chain.broken {
		case breakShort:
			if setOff != 0 {
				t.Fatal("a source that ran short sent a delivery")
			}
			if words, ok := b.shortageWords(chain.supplier.carriers[0]); !ok || !strings.Contains(words, "ran short") {
				t.Fatalf("the supplier's people don't know they ran short: %q", words)
			}
		case breakLate:
			if setOff != 0 && setOff < chain.minute {
				t.Fatal("a held-up delivery set off on time")
			}
		case breakDropped:
			if setOff == 0 || !dropped {
				t.Fatal("a delivery that should be dropped never lay in the street")
			}
		}
		worker := chain.customer.Worker
		if b.Entities[id].Kind == Item && !b.Entities[id].Gone {
			t.Fatal("a delivery outlasted its time")
		}
		if words, ok := b.shortageWords(worker); chain.broken != breakLate && (!ok || !strings.Contains(words, "never came")) {
			t.Fatalf("the %s's keeper doesn't know the %s never came: %q", chain.customer.Kind, chain.goods, words)
		}
		if !restores(t, b, c) {
			t.Fatal("doesn't restore:", b.Validate())
		}
	}
	if len(found) < 3 {
		t.Fatalf("found only %v in 60 seeds", found)
	}

	// Picked up and brought in by someone else, it's taken in all the same.
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	ch := b.supplyChainsOn(1)[0]
	item := "town/delivery-1-test"
	b.Entities[item] = SpatialEntity{Name: ch.goods, Kind: Item, Portable: true, Placement: Placement{HolderID: ch.customer.Worker}}
	b.Deliveries = []Delivery{{Item: item, Carrier: ch.carrier, To: ch.customer.FloorID, Until: 600, Dropped: true}}
	b.supplyRounds(100)
	if !b.Entities[item].Gone || len(b.Deliveries) != 0 || len(b.Shortages) != 0 {
		t.Fatal("a dropped delivery brought in wasn't taken in")
	}
}
