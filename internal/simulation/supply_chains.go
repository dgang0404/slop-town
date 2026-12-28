// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"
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
// so they need no saving; the deliveries under way are saved. A delivery not
// handed over by the time either place closes, or the carrier's shift ends,
// is taken back out of the world.
//
// Streamlining (the plan's step 4). A link gets steadier and quicker the
// same way for anyone, from what has already happened, so it needs no
// saving of its own:
//   - Help counts. Each earlier day someone fetched a business's delivery
//     for its keeper (a request done, quests.go) makes its bad days rarer:
//     the chance falls by helpSteadies in a hundred for each, never below
//     breakFloor.
//   - A better way. After a seeded two to four such helps, the people on
//     the link find a better way: the delivery sets off a seeded quarter to
//     three quarters of an hour sooner, never before it could. On the first
//     day of it, the keeper mentions it, and who helped.
//   - Another pair of hands. A link that went wrong on a seeded two or
//     three of the last seven days takes on another carrier from the
//     supplier's people: when today's carrier is held up or off work, the
//     other takes it at the usual time instead.
//
// Breaks (the plan's step 2). Each chain has its own chance of a bad day, a
// seeded 5 to 20 in a hundred, and on a bad day the seed picks what goes
// wrong, on one of the three links:
//   - The source runs short: nothing is sent.
//   - The carrier is held up, setting off a seeded one to two and a half
//     hours late, and may not get there in time.
//   - The carrier drops the delivery in the street on the way, and goes back
//     to work. It lies where it fell for anyone to pick up, until the day's
//     time for it is over.
// A carrier who isn't at work also means nothing comes. Whatever the cause,
// the business that went without knows only that it didn't come, and its
// workers say so when asked what's up; the supplier's people know when they
// ran short. Tomorrow is another day: every break mends itself. Anyone who
// brings a dropped delivery to someone working there has it taken in, by the
// same rule as the carrier.

var supplyChainPhraseIDs = []string{"chain-ran-short", "chain-never-came", "chain-not-yet", "chain-waiting", "chain-better-way",
	"help-ask-chain", "help-ask-carry", "task-open-chain", "task-done-chain"}

// deliveryWant starts the want of a request for a delivery that hasn't come;
// the goods follow.
const deliveryWant = "delivery:"

// SupplyLink is a kind of business, a kind that can supply it, and what
// comes: one chain's three links as data. The carry is the supplier's own
// helpers, or the workplace's hands. A pack's list adds to these or replaces
// them (content.go), and a town given its content from outside has its own.
type SupplyLink struct {
	ID       string `json:"id"`
	Customer string `json:"customer"` // The kind of business supplied, or "workplace" for the town's own.
	Supplier string `json:"supplier"` // The kind that supplies it, or "workplace" for the town's own.
	Goods    string `json:"goods"`    // What comes; empty from the workplace, which sends what its bench turns out.
}

// supplyLinks are the base game's links between kinds of business. Their
// order is the seed's: a supplier is picked by its place in the list.
var supplyLinks = []SupplyLink{
	{"pub-from-brewery", "pub", "brewery", "cask of ale"},
	{"cafe-from-pottery", "cafe", "pottery", "crate of cups"},
	{"tea-room-from-pottery", "tea-room", "pottery", "crate of teacups"},
	{"tea-room-from-greengrocer", "tea-room", "greengrocer", "basket of fruit"},
	{"cafe-from-greengrocer", "cafe", "greengrocer", "basket of vegetables"},
	{"cafe-from-butcher", "cafe", "butcher", "parcel of sausages"},
	{"tailor-from-haberdasher", "tailor", "haberdasher", "bolt of cloth"},
	{"milliner-from-haberdasher", "milliner", "haberdasher", "roll of ribbon"},
	{"upholsterer-from-haberdasher", "upholsterer", "haberdasher", "bolt of cloth"},
	{"bookshop-from-bindery", "bookshop", "bindery", "parcel of books"},
	{"library-from-bindery", "library", "bindery", "parcel of books"},
	{"bindery-from-print-shop", "bindery", "print-shop", "stack of printed sheets"},
	{"newsagent-from-print-shop", "newsagent", "print-shop", "bundle of newspapers"},
	{"stationer-from-print-shop", "stationer", "print-shop", "box of notepaper"},
	{"school-from-stationer", "school", "stationer", "box of exercise books"},
	{"post-office-from-stationer", "post-office", "stationer", "box of envelopes"},
	{"carpenter-from-smithy", "carpenter", "smithy", "box of nails"},
	{"locksmith-from-smithy", "locksmith", "smithy", "box of key blanks"},
	{"cobbler-from-smithy", "cobbler", "smithy", "box of tacks"},
	{"hardware-shop-from-smithy", "hardware-shop", "smithy", "crate of tools"},
	{"toyshop-from-carpenter", "toyshop", "carpenter", "crate of wooden toys"},
	{"surgery-from-pharmacy", "surgery", "pharmacy", "box of medicines"},
	{"vet-from-pharmacy", "vet", "pharmacy", "box of medicines"},
	{"museum-from-photographer", "museum", "photographer", "box of photographs"},
	{"jeweller-from-watchmaker", "jeweller", "watchmaker", "box of clock parts"},
	{"sweet-shop-from-chandler", "sweet-shop", "chandler", "sack of sugar"},
	{"library-from-bookshop", "library", "bookshop", "parcel of books"},
	{"school-from-bookshop", "school", "bookshop", "box of schoolbooks"},
	{"newsagent-from-sweet-shop", "newsagent", "sweet-shop", "jar of sweets"},
	{"optician-from-watchmaker", "optician", "watchmaker", "box of lenses"},
	{"museum-from-carpenter", "museum", "carpenter", "crate of display stands"},
	{"upholsterer-from-carpenter", "upholsterer", "carpenter", "chair frame"},
	{"pub-from-fishmonger", "pub", "fishmonger", "basket of fish"},
	{"cafe-from-florist", "cafe", "florist", "bunch of flowers"},
	{"tea-room-from-florist", "tea-room", "florist", "bunch of flowers"},
	{"jeweller-from-pawnshop", "jeweller", "pawnshop", "box of old rings"},
	{"barber-from-pharmacy", "barber", "pharmacy", "jar of hair tonic"},
	{"pharmacy-from-chandler", "pharmacy", "chandler", "box of soap"},
	{"hardware-shop-from-chandler", "hardware-shop", "chandler", "box of candles"},
	{"milliner-from-florist", "milliner", "florist", "box of silk flowers"},
	{"pawnshop-from-watchmaker", "pawnshop", "watchmaker", "box of pocket watches"},
	{"bank-from-stationer", "bank", "stationer", "box of ledgers"},
	{"tailor-from-cobbler", "tailor", "cobbler", "box of buttons"},
	{"vet-from-greengrocer", "vet", "greengrocer", "sack of carrots"},
	// The new places (owner, 24 December 2026, by the question tool). The
	// wood and the quarry supply the builder's yard once the edge of town is
	// built; the free kitchen's eggs, once the town has a coop.
	{"fire-station-from-chandler", "fire-station", "chandler", "coil of rope"},
	{"fire-station-from-smithy", "fire-station", "smithy", "stack of buckets"},
	{"builders-yard-from-carpenter", "builders-yard", "carpenter", "load of timber"},
	{"builders-yard-from-smithy", "builders-yard", "smithy", "keg of nails"},
	{"undertaker-from-carpenter", "undertaker", "carpenter", "plain coffin"},
	{"undertaker-from-florist", "undertaker", "florist", "funeral wreath"},
	{hallKindID + "-from-greengrocer", hallKindID, "greengrocer", "sack of vegetables"},
	{hallKindID + "-from-butcher", hallKindID, "butcher", "parcel of meat"},
	// Farms and the mill (owner, 25 December 2026: "mill and press"; farms.go).
	// Only places nothing supplied before, so no other chain changes.
	{"greengrocer-from-farm", "greengrocer", farmKind, "crate of vegetables"},
	{"greengrocer-from-orchard", "greengrocer", orchardKind, "basket of fruit"},
	{"mill-from-farm", millKind, farmKind, "sack of grain"},
	{"press-from-orchard", pressKind, orchardKind, "basket of fruit for pressing"},
	// What the mill and the press make goes on, to food places nothing
	// supplied before (farms.go).
	{"bakeshop-from-mill", "bakeshop", millKind, "sack of flour"},
	{"cookhouse-from-mill", "cookhouse", millKind, "sack of flour"},
	{"confectionery-from-press", "confectionery", pressKind, "jug of fruit juice"},
	{"restaurant-from-press", "restaurant", pressKind, "jug of fruit juice"},
	// A town's dining room (dining.go).
	{"dining-room-from-greengrocer", manorKind, "greengrocer", "crate of vegetables"},
	{"dining-room-from-butcher", manorKind, "butcher", "parcel of meat"},
	{"dining-room-from-fishmonger", manorKind, "fishmonger", "basket of fish"},
	{"park-pavilion-from-greengrocer", pavilionKind, "greengrocer", "basket of salad"},
	{"park-pavilion-from-cafe", pavilionKind, "cafe", "box of sandwiches"},
	{"park-pavilion-from-press", pavilionKind, pressKind, "jug of fruit juice"},
	{"dentist-from-pharmacy", dentistKind, "pharmacy", "box of cotton wool"},
	// The laundry's own work (laundry.go; owner, 27 December 2026).
	{"town-inn-from-laundry", townInnKind, laundryKind, cleanSheets},
	{"baths-from-laundry", bathsKind, laundryKind, "stack of clean towels"},
	{"gym-from-laundry", gymKind, laundryKind, "stack of clean towels"}, // With the brawler's pack.
}

// workplaceSource stands for the town's own workplace,
// whose hands carry for it.
const workplaceSource = "workplace"

const (
	breakLeast, breakMost   = 5, 20   // A chain's chance of a bad day, in a hundred: seeded for each chain.
	lateLeast, lateMost     = 60, 150 // Minutes a held-up carrier sets off late.
	dropLeast, dropMost     = 2, 8    // Minutes out with it before a delivery that's going to be dropped is.
	breakShort, breakLate   = "short", "late"
	breakDropped            = "dropped"
	missedLeast, missedMost = 30, 60 // Minutes overdue before a business notices: seeded for each.
	breakFloor              = 2      // The least chance of a bad day, however steady.
	betterWayLeast          = 2      // Helps before a better way is found: seeded for each link,
	betterWayMost           = 4      // up to this many.
	soonerLeast, soonerMost = 15, 45 // Minutes sooner, once it is.
	handsLeast, handsMost   = 2, 3   // Bad days in the last week before another pair of hands.
	handsWeek               = 7
)

// Seeded: each draws its own (seeded_number.go).
var (
	helpSteadies      = seededNumber{"help steadies", 2, 4}          // In a hundred, off a link's chance of a bad day, for each earlier help.
	deliveryShiftLead = seededNumber{"delivery shift lead", 10, 20}  // Minutes into the carrier's shift before they set off.
	deliveryBeforeEnd = seededNumber{"delivery before end", 75, 105} // Minutes before either closes, or the carrier's shift ends, by when it has set off.
	deliveryAfterOpen = seededNumber{"delivery after open", 20, 40}  // Minutes after both places open before a delivery sets off.
)

// Delivery is a delivery under way: what is carried, by whom, to which
// business, and the last tick it can be handed over.
type Delivery struct {
	Item    string
	Carrier string
	To      string // The business's floor.
	Until   int64
	DropAt  int64    `json:",omitempty"` // On a bad day, the tick from when the carrier drops it in the street.
	Dropped bool     `json:",omitempty"` // It was dropped, and lies where it fell or is in someone else's hands.
	Waiting bool     `json:",omitempty"` // Set aside at the supplier for a carrier who's late or off: anyone may take it.
	Asked   []string `json:",omitempty"` // Asked by the supplier's keeper to carry it (trusted_carrier.go).
	Helper  string   `json:",omitempty"` // A townsperson who offered to fetch it (chain_helpers.go).
	From    string   `json:",omitempty"` // The place the goods yard moved it from, when the supplier ran short (goods_yard.go).
	Stopped bool     `json:",omitempty"` // Whether its carrier stops for a word there has been decided (shift_moments.go).
}

// Shortage is a business that went without its delivery today, or a
// supplier that ran short.
type Shortage struct {
	Floor string // The business that went without, or the supplier that ran short.
	Day   int64
	Goods string
	Other string // The supplier it should have come from, or the business it was for.
	Short bool   `json:",omitempty"` // The supplier ran short; its own people know why.
}

// supplySource is where a delivery comes from: a business, or the town's
// own workplace, and who can carry for it.
type supplySource struct {
	floor, kind string
	carriers    []string
}

// supplyChain is one business's supplier, and today's carrier, time and break.
type supplyChain struct {
	customer       *Business
	supplier       supplySource
	goods, carrier string
	collector      string // One of the shop's own, on a day they fetch it (chain_parts.go).
	minute, until  int64  // Minutes of the day: setting off, and the last for handing over.
	expected       int64  // The minute it would have set off on a good day, as the business knows it.
	broken         string // What goes wrong today, if anything.
}

// breakOn is what goes wrong with this business's supply today, if anything.
func (b *Town) breakOn(bz *Business, day int64) string {
	chance := breakLeast + int(seededSample(b.Seed, "chain/reliability/"+bz.FloorID, 0)%(breakMost-breakLeast+1))
	chance = max(breakFloor, chance-b.numberOf(bz.FloorID, helpSteadies)*b.helpsWith(bz.FloorID, day)-b.councilSteadies(bz)) // Steadier for the help it's had, and the council's carriers (council_meeting.go).
	if !b.chance("chain/break/"+bz.FloorID, uint64(day), uint64(100), int64(chance)) {
		return ""
	}
	return []string{breakShort, breakLate, breakDropped}[seededSample(b.Seed, "chain/break-kind/"+bz.FloorID, uint64(day))%3]
}

// hasSupplyChains reports whether this town's businesses supply each other:
// a sized town big enough for helpers to carry.
func (b *Town) hasSupplyChains() bool {
	return b.MinuteClock && b.Population > townLargest
}

// supplierOf is the business in town that supplies this one, picked by the
// seed among those that could, and what it brings.
func (b *Town) supplierOf(bz *Business) (supplySource, string, bool) {
	options := b.supplierOptions(bz)
	if len(options) == 0 {
		return supplySource{}, "", false
	}
	o := options[seededSample(b.Seed, "chain/supplier/"+bz.FloorID, 0)%uint64(len(options))]
	return o.from, o.goods, true
}

// supplyOption is a place in town that could supply a business, and with what.
type supplyOption struct {
	from  supplySource
	goods string
}

// supplierOptions are all the places in town that could supply a business.
func (b *Town) supplierOptions(bz *Business) []supplyOption {
	var options []supplyOption
	links := b.supplyLinkList()
	// A local round uses the existing carriers, shortages, delays and pay.
	// A pack replacing the routes owns the whole list.
	if bz.Service != nil && bz.Kind == "hospital" && (b.Content == nil || !b.Content.OwnSupplyLinks) {
		for _, supplier := range []string{"pharmacy", "herb-shop"} {
			links = append(slices.Clip(links), SupplyLink{"ward-" + supplier, bz.Kind, supplier, b.phrase("hospital-goods", "bandages")})
		}
	}
	if kind := b.plantTrade(bz); kind != "" && (b.Content == nil || !b.Content.OwnSupplyLinks) {
		if from, goods, ok := strings.Cut(b.phraseBody("plant-route-"+kind, ""), "|"); ok && from != "" && goods != "" {
			links = append(slices.Clip(links), SupplyLink{"garden-to-" + kind, bz.Kind, from, goods})
		}
	}
	for _, l := range links {
		if l.Customer != bz.Kind {
			continue
		}
		if l.Supplier == workplaceSource {
			if len(b.hands) > 0 {
				var hands []string
				for _, h := range b.hands {
					hands = append(hands, h.ID)
				}
				made := b.goods()
				if made == "" {
					continue
				}
				hands = b.withPlayer(b.businessOn(b.InteriorID), hands) // chain_parts.go
				options = append(options, supplyOption{supplySource{b.InteriorID, workplaceSource, hands}, "basket of " + made})
			}
			continue
		}
		for i := range b.Businesses {
			if s := &b.Businesses[i]; s.Kind == l.Supplier && s != bz && !b.notShop(s) && len(s.Helpers) > 0 {
				options = append(options, supplyOption{supplySource{s.FloorID, s.Kind, b.withPlayer(s, s.Helpers)}, l.Goods})
			}
		}
	}
	return options
}

// workplaceCustomer is the town's own workplace as a business supplied,
// in a town with hands: they take in what comes, and the one by the door
// keeps track of it. Nil without hands.
func (b *Town) workplaceCustomer() *Business {
	if len(b.hands) == 0 {
		return nil
	}
	w := &Business{Kind: workplaceSource, FloorID: b.InteriorID}
	if bz := b.workplaceEntry(); bz != nil {
		w.Entry, w.Outside = bz.Entry, bz.Outside
	}
	for _, h := range b.hands {
		if w.Worker == "" && h.Station == "front" {
			w.Worker = h.ID
		} else {
			w.Helpers = append(w.Helpers, h.ID)
		}
	}
	if w.Worker == "" {
		w.Worker, w.Helpers = w.Helpers[0], w.Helpers[1:]
	}
	return w
}

// chainCustomer is the business a delivery to this place is for: one on
// the street, or the town's own workplace.
func (b *Town) chainCustomer(floor string) *Business {
	if floor == b.InteriorID {
		return b.workplaceCustomer()
	}
	return b.businessOn(floor)
}

// chainHours are the minutes of the day a business takes deliveries: its
// hours, or for the workplace, while any of its hands is on shift.
func (b *Town) chainHours(bz *Business) (opens, closes int64) {
	if bz.Kind != workplaceSource {
		k := b.kindOf(bz)
		return int64(k.Opens * 60), int64(k.Closes * 60)
	}
	opens, closes = 24*60, 0
	for i := range b.hands {
		start, end := b.handShift(&b.hands[i])
		opens, closes = min(opens, start), max(closes, end)
	}
	return opens, closes
}

// supplyLinkList is the town's links: its packs', or the base game's.
func (b *Town) supplyLinkList() []SupplyLink {
	links := supplyLinks
	if b.Content != nil && len(b.Content.SupplyLinks) > 0 {
		links = b.Content.SupplyLinks
		if b.Content.OwnSupplyLinks {
			return links
		}
	}
	own := b.workplaceLinks()
	if len(own) == 0 {
		return links
	}
	out := slices.Clone(links)
	for _, l := range own {
		if !slices.ContainsFunc(out, func(o SupplyLink) bool { return o.ID == l.ID }) { // A pack's own link of the same name wins.
			out = append(out, l)
		}
	}
	return out
}

// workplaceLinks are the town's own workplace's links, from its kind's rows
// in the catalog (workplace_input, workplace_customer): what it takes in,
// and who takes what its bench makes.
func (b *Town) workplaceLinks() []SupplyLink {
	var out []SupplyLink
	for _, in := range b.WorkplaceInputs {
		out = append(out, SupplyLink{"workplace-from-" + in.Supplier, workplaceSource, in.Supplier, in.Goods})
	}
	for _, customer := range b.WorkplaceCustomers {
		out = append(out, SupplyLink{customer + "-from-workplace", customer, workplaceSource, ""})
	}
	return out
}

// validWorkplaceSupply checks the workplace's own links.
func (b *Town) validWorkplaceSupply() error {
	for _, l := range b.workplaceLinks() {
		if !validSupplyLink(l) {
			return fmt.Errorf("invalid workplace supply %q", l.ID)
		}
	}
	return nil
}

// validSupplyLink checks a pack's link: kinds as IDs, and goods named
// unless the workplace sends them.
func validSupplyLink(l SupplyLink) bool {
	if !ValidPackID(l.Customer) || !ValidPackID(l.Supplier) || l.Customer == l.Supplier {
		return false
	}
	if l.Supplier == workplaceSource {
		return l.Goods == ""
	}
	return l.Goods != "" && len(l.Goods) <= 40 && !strings.ContainsAny(l.Goods, "{}")
}

// supplyChainsOn are the day's deliveries between businesses.
func (b *Town) supplyChainsOn(day int64) []supplyChain {
	if !b.hasSupplyChains() {
		return nil
	}
	var chains []supplyChain
	customers := make([]*Business, 0, len(b.Businesses)+1)
	for i := range b.Businesses {
		if !b.isWorkplace(&b.Businesses[i]) && !b.Businesses[i].Shut {
			customers = append(customers, &b.Businesses[i]) // The workplace comes in below, with its hands.
		}
	}
	if w := b.workplaceCustomer(); w != nil {
		customers = append(customers, w)
	}
	for _, bz := range customers {
		from, goods, ok := b.supplierOn(bz, day)
		if !ok {
			continue
		}
		opens, closes := b.chainHours(bz)
		lo, end := opens+b.minutes(deliveryAfterOpen), closes
		if s := b.businessOn(from.floor); s != nil {
			sk := b.kindOf(s)
			lo, end = max(lo, int64(sk.Opens*60+b.number(deliveryAfterOpen))), min(end, int64(sk.Closes*60))
		}
		first := b.firstCarrier(bz.FloorID, from.carriers, day)
		broken, hands := b.breakOn(bz, day), b.extraHands(bz, day)
		if goods == "" {
			_, goods, _ = b.supplierOf(bz)
			broken = breakShort // Nothing ripe, and nothing left in store.
		}
		if from.kind == workplaceSource && day > 1 && b.WorkplaceWentWithout == day-1 {
			broken = breakShort // Its own delivery didn't come yesterday: nothing to make it with.
		}
		var chain *supplyChain
		for n := range len(from.carriers) {
			carrier := from.carriers[(first+uint64(n))%uint64(len(from.carriers))]
			_, _, start, stop, ok := b.workShiftOf(carrier)
			if !ok {
				continue
			}
			earliest, latest := max(lo, start+b.minutes(deliveryShiftLead)), min(end, stop)-b.minutes(deliveryBeforeEnd)
			if latest <= earliest {
				continue // Not on shift while both are open.
			}
			if chain != nil && b.offWork(carrier, day) {
				continue // The other pair of hands has to be at work.
			}
			minute := earliest + int64(seededSample(b.Seed, "chain/when/"+bz.FloorID, uint64(day))%uint64(latest-earliest))
			if b.betterWay(bz.FloorID, day) {
				minute = max(earliest, minute-soonerLeast-int64(seededSample(b.Seed, "chain/sooner/"+bz.FloorID, 0)%(soonerMost-soonerLeast+1)))
			}
			c := supplyChain{customer: bz, supplier: from, goods: goods, carrier: carrier, minute: minute,
				until: min(end, stop), expected: minute, broken: broken}
			if chain != nil {
				at := max(earliest, chain.expected) // Another pair of hands, at the usual time.
				if at >= latest {
					continue
				}
				c.minute, c.expected, c.broken = at, chain.expected, ""
				chain = &c
				break
			}
			if broken == breakLate {
				c.minute += lateLeast + int64(seededSample(b.Seed, "chain/late/"+bz.FloorID, uint64(day))%(lateMost-lateLeast+1))
			}
			chain = &c
			if !hands || broken != breakLate && !b.offWork(carrier, day) {
				break
			}
		}
		if chain != nil {
			b.fetchedToday(chain, day, lo, end) // chain_parts.go
			chains = append(chains, *chain)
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
	b.Shortages = slices.DeleteFunc(b.Shortages, func(s Shortage) bool { return s.Day < day }) // Yesterday's are over.
	if len(b.Shortages) == 0 {
		b.Shortages = nil
	}
	b.dropDeliveryRequests(func(q Quest) bool { return q.Day < day }) // Yesterday's are over.
	kept := b.Deliveries[:0]
	for _, d := range b.Deliveries {
		b.pickedUpByHelper(&d) // chain_helpers.go
		item := b.Entities[d.Item]
		holder := item.Placement.HolderID
		if d.Waiting && holder == "" {
			if tick <= d.Until {
				kept = append(kept, d) // Still waiting to go.
			} else {
				b.makeGone(d.Item)
				b.wentWithout(d.To, item.Name, day)
				b.dropDeliveryRequest(d.To, day)
			}
			continue
		}
		d.Waiting = false
		to := b.chainCustomer(d.To)
		takenIn := holder != "" && holder != d.Carrier && to != nil && worksAt(to, holder)
		if holder != "" && holder == d.Carrier && to != nil && b.employedAt(to, holder) && b.seekThere(d.To, b.Entities[holder].Placement.Cell) {
			takenIn = true // Fetched by the shop's own (chain_parts.go).
			b.unload(d.Carrier, d.Item)
		}
		if holder != d.Carrier {
			b.unload(d.Carrier, d.Item) // Handed over, or dropped.
			d.Dropped = d.Dropped || !takenIn
		}
		switch {
		case takenIn:
			b.broughtIn(holder, d.Carrier) // Counted on (job_chain.go).
			b.makeGone(d.Item)             // Taken in by whoever works there, and into the day's work.
			if bz := b.businessOn(d.To); bz != nil {
				turn := b.cameIn(bz, day, tick)                     // chain_parts.go
				b.restock(bz, day, d, max(0, turn.Put)+turn.Packed) // And onto the counter, paid for (shops.go).
			}
			b.dropDeliveryRequest(d.To, day)
		case tick <= d.Until:
			kept = append(kept, d)
		default:
			// Not handed over in time. In the carrier's hands or lying in the
			// street, it's taken back; picked up by someone else, it's theirs.
			b.unload(d.Carrier, d.Item)
			if holder == d.Carrier || holder == "" {
				b.makeGone(d.Item)
			}
			b.wentWithout(d.To, item.Name, day)
			b.dropDeliveryRequest(d.To, day)
		}
	}
	b.Deliveries = kept
	if len(b.Deliveries) == 0 {
		b.Deliveries = nil
	}
	for _, c := range b.supplyChainsOn(day) {
		id := fmt.Sprintf("%s/delivery-%d-%s", url.PathEscape(b.WorldID), day, url.PathEscape(c.customer.FloorID))
		_, sent := b.Entities[id]
		if noticed := b.noticedAt(c); minute >= noticed && minute < noticed+60 { // Out on a break just then, they notice when they're back.
			b.askForDelivery(c, id, day)
		}
		if !sent && c.collector != "" && minute >= c.expected && minute < c.until-b.minutes(deliveryBeforeEnd) {
			sent = b.sendCollector(c, id, tick, minute, day) // chain_parts.go
		}
		if !sent && c.broken != breakShort && minute == c.expected && minute < c.until-b.minutes(deliveryBeforeEnd) && !b.carrierFree(c, day) {
			sent = b.setAside(c, id, tick, minute) // The carrier is late or off: it waits to go.
		}
		waiting := slices.IndexFunc(b.Deliveries, func(d Delivery) bool { return d.Item == id && d.Waiting })
		if waiting < 0 && !sent && c.broken == breakShort && minute >= c.minute && minute < c.until-b.minutes(deliveryBeforeEnd) {
			sent = b.redirect(c, id, tick, minute, day) // From another place with some to spare (goods_yard.go).
		}
		if waiting >= 0 && (c.carrying() != b.playerID() || minute >= b.noticedAt(c)) { // Kept a while for the player whose turn it is.
			b.sendCarter(&b.Deliveries[waiting], c, tick, minute, day) // goods_yard.go
			b.lendHands(&b.Deliveries[waiting], day)                   // chain_helpers.go
			b.askTrusted(&b.Deliveries[waiting], day)                  // trusted_carrier.go
		}
		if c.broken == breakShort && minute == c.minute {
			// The source ran short: its people know from when it would have gone.
			b.Shortages = append(b.Shortages, Shortage{Floor: c.supplier.floor, Day: day, Goods: c.goods, Other: c.customer.FloorID, Short: true})
		}
		if !sent && minute == c.until-b.minutes(deliveryBeforeEnd) {
			// Never set off: the source ran short, or the carrier wasn't at
			// work, or was held up too long.
			b.wentWithout(c.customer.FloorID, c.goods, day)
			continue
		}
		// It sets off once the carrier is at work from its time, while
		// there's still time to get there.
		if sent && waiting < 0 || waiting >= 0 && b.Deliveries[waiting].Helper != "" || c.broken == breakShort || minute < c.minute || minute >= c.until-b.minutes(deliveryBeforeEnd) {
			continue
		}
		if c.collector != "" && minute < b.noticedAt(c) || c.carrier == b.playerID() {
			continue // The shop's own are to fetch it, or it's the player's to pick up.
		}
		e := b.Entities[c.carrier]
		if !e.aware() || e.Dead || e.HeldUntil > 0 || e.PausedUntil > tick || !b.seekThere(c.supplier.floor, e.Placement.Cell) || b.offWork(c.carrier, day) ||
			slices.ContainsFunc(b.Deliveries, func(d Delivery) bool { return d.Carrier == c.carrier && !d.Waiting || d.Helper == c.carrier }) {
			continue // Not at work just now, or gone for another.
		}
		b.packedUp(c, day, tick) // chain_parts.go
		item := SpatialEntity{Name: c.goods, Kind: Item, Portable: true}
		if waiting >= 0 {
			item = b.Entities[id] // Picked up from where it waited.
			b.Deliveries = slices.Delete(b.Deliveries, waiting, waiting+1)
		}
		item.Placement = Placement{HolderID: c.carrier}
		b.Entities[id] = item
		e.Carrying = id
		b.Entities[c.carrier] = e
		d := Delivery{Item: id, Carrier: c.carrier, To: c.customer.FloorID, Until: tick + c.until - minute}
		if c.broken == breakDropped {
			d.DropAt = tick + dropLeast + int64(seededSample(b.Seed, "chain/drop/"+c.customer.FloorID, uint64(day))%(dropMost-dropLeast+1))
		}
		b.Deliveries = append(b.Deliveries, d)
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
	if d.DropAt > 0 && b.now >= d.DropAt && (b.inPlace(at, b.StreetID) || b.sideStreetOn(at.FloorID) != nil) {
		return act(Proposal{Action: ActionDrop, Args: ActionArgs{Target: d.Item}}), true // A bad day: it slips (supply_chains.go).
	}
	if !b.seekThere(d.To, at) {
		if b.homeAt(at) != nil || b.businessAt(at) != nil {
			return act(Proposal{Action: ActionGoOut}), true
		}
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: d.To}}), true
	}
	bz := b.chainCustomer(d.To)
	staff := staffOf(bz)
	if d.Helper == id { // A helper takes it to the keeper who asked, if they're there (chain_helpers.go).
		staff = append([]string{bz.Worker}, staff...)
	}
	for _, worker := range staff {
		w := b.Entities[worker]
		if worker == id || !w.aware() || w.Dead || !b.seekThere(d.To, w.Placement.Cell) || w.Placement.HolderID != "" {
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
	if b.WorkplaceWentWithout < 0 || b.WorkplaceWentWithout > 0 && !b.hasSupplyChains() {
		return fmt.Errorf("the workplace went without on day %d", b.WorkplaceWentWithout)
	}
	if len(b.Deliveries) == 0 {
		return nil
	}
	if !b.hasSupplyChains() {
		return fmt.Errorf("deliveries in a town without supply chains")
	}
	seen := map[string]bool{}
	for _, d := range b.Deliveries {
		item, carrier := b.Entities[d.Item], b.Entities[d.Carrier]
		carried := !d.Dropped && carrier.Carrying == d.Item && item.Placement.HolderID == d.Carrier
		waits := d.Waiting && !d.Dropped && (item.Placement.HolderID == "" || item.Placement.HolderID == d.Helper) && carrier.Carrying != d.Item
		if item.Kind != Item || item.Gone || carrier.Kind != Actor || carried == (d.Dropped || d.Waiting) || d.Waiting && !waits ||
			b.chainCustomer(d.To) == nil || seen[d.Item] || carried && seen[d.Carrier] || d.Helper != "" && b.Entities[d.Helper].Kind != Actor {
			return fmt.Errorf("delivery %q", d.Item)
		}
		seen[d.Item] = true
		if carried {
			seen[d.Carrier] = true
		}
	}
	for _, s := range b.Shortages {
		if s.Floor == "" || s.Goods == "" || s.Other == "" {
			return fmt.Errorf("shortage at %q", s.Floor)
		}
	}
	return nil
}

// carrierFree reports whether today's carrier can take the delivery at all: not
// held up, and at work today.
func (b *Town) carrierFree(c supplyChain, day int64) bool {
	e := b.Entities[c.carrier]
	if c.carrier == b.playerID() {
		return false // It's put by for them to take, or leave (chain_parts.go).
	}
	return c.broken != breakLate && e.aware() && !e.Dead && !b.offWork(c.carrier, day)
}

// setAside leaves a delivery its carrier can't take yet where someone working
// at the supplier stands, for the carrier to pick up later or anyone to take.
// With nobody there, it isn't got ready.
func (b *Town) setAside(c supplyChain, id string, tick, minute int64) bool {
	staff := slices.Clone(c.supplier.carriers)
	if bz := b.businessOn(c.supplier.floor); bz != nil && bz.FloorID == c.supplier.floor {
		staff = append(staff, bz.Worker)
	}
	for _, who := range staff {
		e := b.Entities[who]
		if !e.aware() || e.Dead || !b.seekThere(c.supplier.floor, e.Placement.Cell) {
			continue
		}
		b.Entities[id] = SpatialEntity{Name: c.goods, Kind: Item, Portable: true, Placement: Placement{Cell: e.Placement.Cell}}
		b.Deliveries = append(b.Deliveries, Delivery{Item: id, Carrier: c.carrier, To: c.customer.FloorID, Until: tick + c.until - minute, Waiting: true})
		return true
	}
	return false
}

// helpsWith counts the days before this one that someone fetched this
// business's delivery for its keeper.
func (b *Town) helpsWith(floor string, day int64) int {
	n := 0
	for _, q := range b.Quests {
		if q.From != "" && q.DoneBy != "" && q.Day < day && q.ID == deliveryRequestID(floor, q.Day) {
			n++
		}
	}
	return n
}

// betterWay reports whether the people on this business's link have found
// a better way by this day.
func (b *Town) betterWay(floor string, day int64) bool {
	need := betterWayLeast + int(seededSample(b.Seed, "chain/better-way/"+floor, 0)%(betterWayMost-betterWayLeast+1))
	return b.helpsWith(floor, day) >= need
}

// extraHands reports whether this business's link has taken on another pair
// of hands: it went wrong on enough of the last week's days.
func (b *Town) extraHands(bz *Business, day int64) bool {
	need := handsLeast + int(seededSample(b.Seed, "chain/hands/"+bz.FloorID, 0)%(handsMost-handsLeast+1))
	bad := 0
	for d := max(1, day-handsWeek); d < day; d++ {
		if b.breakOn(bz, d) != "" {
			bad++
		}
	}
	return bad >= need
}

// betterWayWords is what the keeper says on the first day of a better way,
// asked what's up: that it comes sooner now, and who helped. Not to the
// helper, who knows.
func (b *Town) betterWayWords(id, speaker string, day int64) (string, bool) {
	for _, c := range b.supplyChainsOn(day) {
		floor := c.customer.FloorID
		if c.customer.Worker != id || !b.betterWay(floor, day) || b.betterWay(floor, day-1) {
			continue
		}
		helper := ""
		for _, q := range b.Quests {
			if q.From != "" && q.DoneBy != "" && q.Day < day && q.ID == deliveryRequestID(floor, q.Day) {
				helper = q.DoneBy
			}
		}
		if helper == "" || helper == speaker {
			continue
		}
		vars := map[string]string{"goods": c.goods, "place": b.placeName(c.supplier.floor), "helper": b.theName(helper)}
		return b.fillPhrase("chain-better-way", "The {goods} from {place} come sooner now. {helper} lent a hand, and it got everyone thinking.", vars), true
	}
	return "", false
}

// noticedAt is the minute a business notices its delivery is overdue: a
// seeded half hour to an hour after it would come on a good day.
func (b *Town) noticedAt(c supplyChain) int64 {
	return c.expected + missedLeast + int64(seededSample(b.Seed, "chain/missed/"+c.customer.FloorID, 0)%(missedMost-missedLeast+1))
}

// deliveryRequestID is the request for a business's delivery on a day.
func deliveryRequestID(floor string, day int64) string {
	return fmt.Sprintf("%sdelivery-%d-%s", errandPrefix, day, url.PathEscape(floor))
}

// askForDelivery has the business's keeper, at work and noticing it hasn't
// come, ready to ask whoever offers to help to fetch it (quests.go). They
// don't know why it hasn't come, so they may ask for something that can't
// be had. Someone with a request already out keeps to that one.
func (b *Town) askForDelivery(c supplyChain, id string, day int64) {
	keeper := c.customer.Worker
	e := b.Entities[keeper]
	if item, sent := b.Entities[id]; sent && item.Gone || !e.aware() || e.Dead || !b.seekThere(c.customer.FloorID, e.Placement.Cell) {
		return
	}
	if _, open := b.openRequest(keeper); open {
		return
	}
	q := Quest{ID: deliveryRequestID(c.customer.FloorID, day), Giver: keeper, Want: deliveryWant + c.goods, Day: day, From: c.supplier.floor}
	if slices.ContainsFunc(b.Quests, func(o Quest) bool { return o.ID == q.ID }) {
		return
	}
	b.Quests = append(slices.Clip(b.Quests), q)
	b.note(keeper, "request_made", EventPayload{Errand: q.ID})
}

// dropDeliveryRequest drops the day's request for a business's delivery,
// once it came some other way or the day's time for it is over.
func (b *Town) dropDeliveryRequest(floor string, day int64) {
	id := deliveryRequestID(floor, day)
	b.dropDeliveryRequests(func(q Quest) bool { return q.ID == id })
}

func (b *Town) dropDeliveryRequests(which func(Quest) bool) {
	for i, q := range b.Quests {
		if q.From == "" || q.DoneBy != "" || q.Dropped || !which(q) {
			continue
		}
		b.Quests = slices.Clone(b.Quests) // A staged turn shares the slice with the committed state.
		b.Quests[i].Dropped = true
		b.note(q.Giver, "request_dropped", EventPayload{Errand: q.ID})
	}
}

// unload takes a delivery off its carrier, once it has left their hands.
func (b *Town) unload(carrier, item string) {
	if e := b.Entities[carrier]; e.Carrying == item {
		e.Carrying = ""
		b.Entities[carrier] = e
	}
}

// wentWithout records that a business's delivery didn't come today.
func (b *Town) wentWithout(floor, goods string, day int64) {
	from := ""
	if bz := b.chainCustomer(floor); bz != nil {
		if s, _, ok := b.supplierOn(bz, day); ok {
			from = s.floor
		}
	}
	if from == "" || slices.ContainsFunc(b.Shortages, func(s Shortage) bool { return s.Floor == floor && !s.Short }) {
		return
	}
	b.Shortages = append(b.Shortages, Shortage{Floor: floor, Day: day, Goods: goods, Other: from})
	if bz := b.businessOn(floor); bz != nil {
		b.wipeMenu(bz, day) // dining.go
	}
	if floor == b.InteriorID {
		b.WorkplaceWentWithout = day // Tomorrow it has nothing to send on.
	}
}

// shortageWords is what someone who works at a business says, asked what's
// up, when today's delivery didn't come or they had none to send. A business
// notices a delivery is overdue a seeded half hour to an hour after it would
// have come on a good day.
func (b *Town) shortageWords(id string) (string, bool) {
	if words, ok := b.postRoundWords(id); ok { // post_round.go
		return words, true
	}
	if words, ok := b.yardWords(id); ok { // goods_yard.go
		return words, true
	}
	day := townDay(b.now)
	for _, s := range b.Shortages {
		if s.Day != day || !b.worksOn(id, s.Floor) {
			continue
		}
		vars := map[string]string{"goods": s.Goods, "place": b.placeName(s.Other)}
		if s.Short {
			return b.fillPhrase("chain-ran-short", "We ran short today. There was no "+s.Goods+" to send "+vars["place"]+".", vars), true
		}
		return b.fillPhrase("chain-never-came", "The "+s.Goods+" from "+vars["place"]+" never came today.", vars), true
	}
	for _, d := range b.Deliveries {
		if !d.Waiting {
			continue
		}
		for _, c := range b.supplyChainsOn(day) {
			if c.customer.FloorID == d.To && b.worksOn(id, cmp.Or(d.From, c.supplier.floor)) {
				goods := b.Entities[d.Item].Name
				vars := map[string]string{"goods": goods, "place": b.placeName(d.To)}
				return b.fillPhrase("chain-waiting", "The "+goods+" for "+vars["place"]+" is waiting to go.", vars), true
			}
		}
	}
	minute := b.ClockMinute(b.now)
	for _, c := range b.supplyChainsOn(day) {
		if !worksAt(c.customer, id) {
			continue
		}
		item, sent := b.Entities[fmt.Sprintf("%s/delivery-%d-%s", url.PathEscape(b.WorldID), day, url.PathEscape(c.customer.FloorID))]
		if minute < b.noticedAt(c) || sent && item.Gone { // Not due yet, or taken in.
			continue
		}
		vars := map[string]string{"goods": c.goods, "place": b.placeName(c.supplier.floor)}
		return b.fillPhrase("chain-not-yet", "The "+c.goods+" from "+vars["place"]+" hasn't come yet today.", vars), true
	}
	return "", false
}

// worksOn reports whether someone works at this business, or at the town's
// own workplace.
func (b *Town) worksOn(id, floor string) bool {
	if floor == b.InteriorID {
		r := b.role(id) // The workplace's own staff and hands; not those at the table.
		return b.handOf(id) != nil || r != "" && !slices.Contains(tableRoles, r)
	}
	bz := b.businessOn(floor)
	return bz != nil && worksAt(bz, id)
}
