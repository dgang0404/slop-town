// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
)

// Supply chains, the first one: jobs (docs/plans/supply-chains.md; the
// owner's decisions of 13 December 2026). In a big town, where businesses
// have helpers, a business can be supplied by another one in town, in three
// links:
//   - The source: a business that makes or keeps something another uses,
//     such as the brewery's ale for the pub, or the smithy's nails for the
//     carpenter. Which supplier serves which business is the seed's choice
//     among those in town.
//   - The carry: one of the supplier's helpers, on shift, picked by the seed
//     each day, takes the delivery down the street at a seeded time while
//     both places are open.
//   - The hand-out: whoever works at the business they bring it to takes it,
//     and it goes into the day's work.
//
// The links are worked out from the seed and the town's businesses each day,
// so they need no saving; the deliveries under way are saved. Nothing goes
// wrong yet: breaks come at the plan's step 2. A delivery not handed over by
// the time either place closes, or the carrier's shift ends, is taken back
// out of the world.

// supplyLink is a business, one that can supply it, and what comes.
type supplyLink struct{ customer, supplier, goods string }

// supplyLinks are the base game's links between kinds of business.
var supplyLinks = []supplyLink{
	{"pub", "brewery", "cask of ale"},
	{"cafe", "pottery", "crate of cups"},
	{"tea-room", "pottery", "crate of teacups"},
	{"tea-room", "greengrocer", "basket of fruit"},
	{"cafe", "greengrocer", "basket of vegetables"},
	{"cafe", "butcher", "parcel of sausages"},
	{"tailor", "haberdasher", "bolt of cloth"},
	{"milliner", "haberdasher", "roll of ribbon"},
	{"upholsterer", "haberdasher", "bolt of cloth"},
	{"bookshop", "bindery", "parcel of books"},
	{"library", "bindery", "parcel of books"},
	{"bindery", "print-shop", "stack of printed sheets"},
	{"newsagent", "print-shop", "bundle of newspapers"},
	{"stationer", "print-shop", "box of notepaper"},
	{"school", "stationer", "box of exercise books"},
	{"post-office", "stationer", "box of envelopes"},
	{"carpenter", "smithy", "box of nails"},
	{"locksmith", "smithy", "box of key blanks"},
	{"cobbler", "smithy", "box of tacks"},
	{"hardware-shop", "smithy", "crate of tools"},
	{"toyshop", "carpenter", "crate of wooden toys"},
	{"surgery", "pharmacy", "box of medicines"},
	{"vet", "pharmacy", "box of medicines"},
	{"museum", "photographer", "box of photographs"},
	{"jeweller", "watchmaker", "box of clock parts"},
	{"sweet-shop", "chandler", "sack of sugar"},
	{"library", "bookshop", "parcel of books"},
	{"school", "bookshop", "box of schoolbooks"},
	{"newsagent", "sweet-shop", "jar of sweets"},
	{"optician", "watchmaker", "box of lenses"},
	{"museum", "carpenter", "crate of display stands"},
	{"upholsterer", "carpenter", "chair frame"},
	{"pub", "fishmonger", "basket of fish"},
	{"cafe", "florist", "bunch of flowers"},
	{"tea-room", "florist", "bunch of flowers"},
	{"jeweller", "pawnshop", "box of old rings"},
	{"barber", "pharmacy", "jar of hair tonic"},
	{"pharmacy", "chandler", "box of soap"},
	{"hardware-shop", "chandler", "box of candles"},
	{"milliner", "florist", "box of silk flowers"},
	{"pawnshop", "watchmaker", "box of pocket watches"},
	{"bank", "stationer", "box of ledgers"},
	{"tailor", "cobbler", "box of buttons"},
	{"vet", "greengrocer", "sack of carrots"},
	// The town's own workplace sends what its bench turns out (workplace_goods.go).
	{"cafe", workplaceSource, ""},
	{"tea-room", workplaceSource, ""},
	{"pub", workplaceSource, ""},
	{"school", workplaceSource, ""},
}

// workplaceSource stands for the town's own workplace, the bakery or its like,
// whose hands carry for it.
const workplaceSource = "workplace"

const (
	deliveryAfterOpen = 30 // Minutes after both places open before a delivery sets off.
	deliveryBeforeEnd = 90 // Minutes before either closes, or the carrier's shift ends, by when it has set off.
	deliveryShiftLead = 15 // Minutes into the carrier's shift before they set off.
)

// Delivery is a delivery under way: what is carried, by whom, to which
// business, and the last tick it can be handed over.
type Delivery struct {
	Item    string
	Carrier string
	To      string // The business's floor.
	Until   int64
}

// supplySource is where a delivery comes from: a business, or the town's
// own workplace, and who can carry for it.
type supplySource struct {
	floor, kind string
	carriers    []string
}

// supplyChain is one business's supplier, and today's carrier and time.
type supplyChain struct {
	customer       *Business
	supplier       supplySource
	goods, carrier string
	minute, until  int64 // Minutes of the day: setting off, and the last for handing over.
}

// hasSupplyChains reports whether this town's businesses supply each other:
// a sized town big enough for helpers to carry.
func (b *Town) hasSupplyChains() bool {
	return b.sized() && b.MinuteClock && b.Population > townLargest
}

// supplierOf is the business in town that supplies this one, picked by the
// seed among those that could, and what it brings.
func (b *Town) supplierOf(bz *Business) (supplySource, string, bool) {
	type option struct {
		from  supplySource
		goods string
	}
	var options []option
	for _, l := range supplyLinks {
		if l.customer != bz.Kind {
			continue
		}
		if l.supplier == workplaceSource {
			if len(b.Hands) > 0 {
				var hands []string
				for _, h := range b.Hands {
					hands = append(hands, h.ID)
				}
				made := b.goods() // What its bench turns out, bread when it says nothing.
				if made == "" {
					made = "bread"
				}
				options = append(options, option{supplySource{b.InteriorID, workplaceSource, hands}, "basket of " + made})
			}
			continue
		}
		for i := range b.Businesses {
			if s := &b.Businesses[i]; s.Kind == l.supplier && s != bz && !b.townKept(s) && len(s.Helpers) > 0 {
				options = append(options, option{supplySource{s.FloorID, s.Kind, s.Helpers}, l.goods})
			}
		}
	}
	if len(options) == 0 {
		return supplySource{}, "", false
	}
	o := options[seededSample(b.Seed, "chain/supplier/"+bz.FloorID, 0)%uint64(len(options))]
	return o.from, o.goods, true
}

// supplyChainsOn are the day's deliveries between businesses.
func (b *Town) supplyChainsOn(day int64) []supplyChain {
	if !b.hasSupplyChains() {
		return nil
	}
	var chains []supplyChain
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		from, goods, ok := b.supplierOf(bz)
		if !ok {
			continue
		}
		ck := b.kindOf(bz)
		lo, end := int64(ck.Opens*60+deliveryAfterOpen), int64(ck.Closes*60)
		if s := b.businessOn(from.floor); s != nil {
			sk := b.kindOf(s)
			lo, end = max(lo, int64(sk.Opens*60+deliveryAfterOpen)), min(end, int64(sk.Closes*60))
		}
		first := seededSample(b.Seed, "chain/carrier/"+bz.FloorID, uint64(day))
		for n := range len(from.carriers) {
			carrier := from.carriers[(first+uint64(n))%uint64(len(from.carriers))]
			_, _, start, stop, ok := b.workShiftOf(carrier)
			if !ok {
				continue
			}
			earliest, latest := max(lo, start+deliveryShiftLead), min(end, stop)-deliveryBeforeEnd
			if latest <= earliest {
				continue // Not on shift while both are open.
			}
			minute := earliest + int64(seededSample(b.Seed, "chain/when/"+bz.FloorID, uint64(day))%uint64(latest-earliest))
			chains = append(chains, supplyChain{customer: bz, supplier: from, goods: goods,
				carrier: carrier, minute: minute, until: min(end, stop)})
			break
		}
	}
	return chains
}

// supplyRounds runs each minute: deliveries set off at their time, and those
// handed over, or not handed over in time, leave the world.
func (b *Town) supplyRounds(tick int64) {
	if !b.hasSupplyChains() {
		return
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	kept := b.Deliveries[:0]
	for _, d := range b.Deliveries {
		if tick <= d.Until && b.Entities[d.Item].Placement.HolderID == d.Carrier {
			kept = append(kept, d)
			continue
		}
		// Taken in by whoever works there, and into the day's work; or not
		// handed over in time, and taken back.
		b.makeGone(d.Item)
		if e := b.Entities[d.Carrier]; e.Carrying == d.Item {
			e.Carrying = ""
			b.Entities[d.Carrier] = e
		}
	}
	b.Deliveries = kept
	if len(b.Deliveries) == 0 {
		b.Deliveries = nil
	}
	for _, c := range b.supplyChainsOn(day) {
		// It sets off once the carrier is at work from its time, while
		// there's still time to get there.
		if minute < c.minute || minute >= c.until-deliveryBeforeEnd {
			continue
		}
		id := fmt.Sprintf("%s/delivery-%d-%s", url.PathEscape(b.WorldID), day, url.PathEscape(c.customer.FloorID))
		if _, sent := b.Entities[id]; sent {
			continue
		}
		e := b.Entities[c.carrier]
		if !e.aware() || e.Dead || e.HeldUntil > 0 || e.PausedUntil > tick || !b.seekThere(c.supplier.floor, e.Placement.Cell) || b.offWork(c.carrier, day) ||
			slices.ContainsFunc(b.Deliveries, func(d Delivery) bool { return d.Carrier == c.carrier }) {
			continue // Not at work just now.
		}
		b.Entities[id] = SpatialEntity{Name: c.goods, Kind: Item, Portable: true, Placement: Placement{HolderID: c.carrier}}
		e.Carrying = id
		b.Entities[c.carrier] = e
		b.Deliveries = append(b.Deliveries, Delivery{Item: id, Carrier: c.carrier, To: c.customer.FloorID,
			Until: tick + c.until - minute})
	}
}

// deliveryTurn is a carrier's move while carrying a delivery: to the
// business it's for, and up to someone who works there, to hand it over.
func (b *Town) deliveryTurn(id string, e SpatialEntity, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	i := slices.IndexFunc(b.Deliveries, func(d Delivery) bool { return d.Carrier == id })
	if i < 0 {
		return spatialEffect{}, false
	}
	d := b.Deliveries[i]
	if b.Entities[d.Item].Placement.HolderID != id {
		return spatialEffect{}, false
	}
	at := e.Placement.Cell
	if at.FloorID != d.To {
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return act(Proposal{Action: ActionGoOut}), true
		}
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: d.To}}), true
	}
	bz := b.businessOn(d.To)
	for _, worker := range staffOf(bz) {
		w := b.Entities[worker]
		if !w.aware() || w.Dead || w.Placement.Cell.FloorID != d.To || w.Placement.HolderID != "" {
			continue
		}
		if inReach(at, w.Placement.Cell) {
			return act(Proposal{Action: ActionGive, Args: ActionArgs{Target: d.Item, Container: worker}}), true
		}
		if effect, ok := b.walkUpTo(id, e, w.Placement.Cell); ok {
			return effect, true
		}
	}
	return spatialEffect{}, true // Waiting for someone to take it.
}

// validDeliveries checks the deliveries under way: each carried by a
// townsperson in a town with supply chains, to a business.
func (b *Town) validDeliveries() error {
	if len(b.Deliveries) == 0 {
		return nil
	}
	if !b.hasSupplyChains() {
		return fmt.Errorf("deliveries in a town without supply chains")
	}
	seen := map[string]bool{}
	for _, d := range b.Deliveries {
		item, carrier := b.Entities[d.Item], b.Entities[d.Carrier]
		if item.Kind != Item || item.Gone || carrier.Kind != Actor || carrier.Carrying != d.Item || b.businessOn(d.To) == nil || seen[d.Item] || seen[d.Carrier] {
			return fmt.Errorf("delivery %q", d.Item)
		}
		seen[d.Item], seen[d.Carrier] = true, true
	}
	return nil
}
