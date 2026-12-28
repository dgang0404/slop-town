// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// TestBusinessesSupplyEachOther plays a working day in a large town and
// checks the first supply chain (docs/plans/supply-chains.md): each delivery
// sets off from its supplier in a helper's hands, is carried to the business
// it's for and handed to someone who works there, then leaves the world.
// Villages have no chains.
func TestBusinessesSupplyEachOther(t *testing.T) {
	t.Parallel()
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
			if !d.Waiting && !d.Dropped && b.Entities[d.Item].Placement.HolderID != d.Carrier {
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
// carrier sets off late, picking up what was set aside for them; a dropped delivery lies in the street, off its
// carrier's hands. Each time, the business that went without knows only
// that it never came. A dropped delivery brought in by someone else is
// taken in like any other.
func TestSupplyChainsBreak(t *testing.T) {
	t.Parallel()
	found := map[string]bool{}
	for seed := int64(1); seed <= 60 && len(found) < 3; seed++ {
		c := townWith(t, seed, TownLarge, 0, -1, nil)
		var chain supplyChain
		rounds := c.town.supplyChainsOn(1)
		for _, ch := range rounds {
			// A carrier on a day off never sets out, and one with another
			// round may still be on it. To exercise dropping the parcel,
			// find a round they are free to walk.
			others := slices.ContainsFunc(rounds, func(o supplyChain) bool {
				return o.carrier == ch.carrier && o.customer.FloorID != ch.customer.FloorID
			})
			if ch.broken == breakDropped && (c.town.offWork(ch.carrier, 1) || others) {
				continue
			}
			if c.town.offWork(ch.customer.Worker, 1) || slices.ContainsFunc(rounds, func(o supplyChain) bool {
				return o.supplier.floor == ch.customer.FloorID && o.broken == breakShort
			}) {
				continue // Not there to notice, or short themselves, which they'd say first.
			}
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
			if b.Entities[id].Placement.HolderID == chain.carrier && setOff == 0 {
				setOff = now
			}
			if item := b.Entities[id]; item.Kind == Item && !item.Gone && item.Placement.HolderID == "" && setOff != 0 {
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

// TestHelpWithAHeldUpDelivery plays a day whose delivery is held up
// (docs/plans/supply-chains.md, step 3). At the time it would go on a good
// day it's set aside at the supplier, and its people say it's waiting. The
// business's keeper, once it's overdue, asks whoever offers to help to fetch
// it, and the player has it in their tasks. The player takes it from the
// supplier and gives it to the keeper, who is pleased and takes it in; the
// carrier, when they come, has nothing to carry.
func TestHelpWithAHeldUpDelivery(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed <= 60; seed++ {
		c := townWith(t, seed, TownLarge, 0, -1, nil)
		var chain supplyChain
		for _, ch := range c.town.supplyChainsOn(1) {
			if ch.broken == breakLate && c.town.noticedAt(ch) < ch.minute && ch.minute < ch.until-c.town.minutes(deliveryBeforeEnd) {
				chain = ch
				break
			}
		}
		if chain.broken == "" {
			continue
		}
		const player = "town/player"
		keeper, id := chain.customer.Worker, "town/delivery-1-"+url.PathEscape(chain.customer.FloorID)
		asks := func() bool { // At work, and noticing it: from its minute, or once back from a break.
			_, open := c.town.openRequest(keeper)
			return open
		}
		for i := 0; c.town.ClockMinute(c.clock.Tick()) <= c.town.noticedAt(chain) || !asks() && c.town.ClockMinute(c.clock.Tick()) < chain.minute-5; i++ {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("w-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		b := c.town
		b.now = c.clock.Tick()
		t.Logf("seed %d: %s from %s to %s, due %d, late to %d", seed, chain.goods, chain.supplier.kind, chain.customer.Kind, chain.expected, chain.minute)
		if !asks() || !slices.ContainsFunc(b.Deliveries, func(d Delivery) bool { return d.Item == id && d.Waiting }) {
			continue // Someone has gone for it already, or the keeper's away: another town.
		}
		item := b.Entities[id]
		if item.Kind != Item || item.Placement.HolderID != "" || len(b.Deliveries) == 0 {
			t.Skip("nobody at the supplier to set it aside") // Allowed: then nothing waits.
		}
		if words, ok := b.shortageWords(chain.supplier.carriers[0]); !ok || !strings.Contains(words, "waiting to go") {
			t.Fatalf("the supplier's people don't say it's waiting: %q", words)
		}
		if !b.Entities[keeper].aware() {
			t.Skip("the keeper isn't about")
		}
		moveTo(b, player, b.Entities[keeper].Placement)
		reply := askForHelp(t, c, player, keeper, "ask")
		if !strings.Contains(reply, "hasn't come. If you could fetch it") {
			t.Fatal(reply)
		}
		if tasks := c.town.OpenTasks(player); len(tasks) != 1 || !strings.HasPrefix(tasks[0], "Fetch the "+chain.goods+" from") {
			t.Fatal(tasks)
		}
		moveTo(c.town, player, c.town.Entities[id].Placement)
		if r := take(c, id, "take"); r.Status != "accepted" {
			t.Fatal(r)
		}
		moveTo(c.town, player, c.town.Entities[keeper].Placement)
		liked := c.town.Entities[keeper].Affection[player]
		r := c.Submit(player, spatialProposal(c, "give", ActionGive, ActionArgs{Target: id, Container: keeper}))
		if r.Status != "accepted" || !strings.Contains(r.Message, "just what I needed") {
			t.Fatal(r)
		}
		if r := c.Submit(player, spatialProposal(c, "after", ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		b = c.town
		// The keeper warms to the player, at their own pace: someone who
		// clashes with them keeps half a step for next time, and someone worn
		// out by company warms to nobody until they've rested (affection.go).
		k := b.Entities[keeper]
		warmed := k.Affection[player] > liked || b.wornOut(k) || k.HalfWarm[player]
		if !b.Entities[id].Gone || len(b.OpenTasks(player)) != 0 || len(b.DoneTasks(player)) != 1 || !warmed {
			t.Fatal("not taken in, or the task isn't done", b.Entities[id].Gone, b.OpenTasks(player), b.DoneTasks(player), k.Affection[player], liked, b.wornOut(k))
		}
		if !restores(t, b, c) {
			t.Fatal("doesn't restore:", b.Validate())
		}
		return
	}
	t.Fatal("no held-up delivery in 60 seeds")
}

// TestSupplyChainsStreamline checks the plan's step 4 in a large town: help
// given on earlier days makes a link's bad days rarer, and after enough of
// it a better way brings deliveries sooner, which the keeper mentions once,
// not to the helper; and a link that keeps going wrong takes on another
// pair of hands, who carry at the usual time when the carrier is held up.
func TestSupplyChainsStreamline(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	chains := b.supplyChainsOn(1)
	if len(chains) == 0 {
		t.Fatal("no chains")
	}
	bad := func(bz *Business) int {
		n := 0
		for day := int64(20); day < 420; day++ {
			if b.breakOn(bz, day) != "" {
				n++
			}
		}
		return n
	}
	ch := chains[0]
	floor, keeper := ch.customer.FloorID, ch.customer.Worker
	before := bad(ch.customer)
	helped := func(days int64) {
		b.Quests = nil
		for day := int64(1); day <= days; day++ {
			b.Quests = append(b.Quests, Quest{ID: deliveryRequestID(floor, day), Giver: keeper, Want: deliveryWant + ch.goods,
				Day: day, From: ch.supplier.floor, Told: []string{"town/player"}, DoneBy: "town/player"})
		}
	}
	helped(10)
	after := bad(ch.customer)
	t.Logf("%s: %d bad days in 400 before help, %d after", ch.customer.Kind, before, after)
	if after >= before {
		t.Fatal("help didn't make the link steadier")
	}

	// A better way: from the day after the helps that find it, sooner.
	helped(0)
	plain := b.supplyChainsOn(30)
	helped(betterWayMost)
	sooner := b.supplyChainsOn(30)
	earlier := false
	for i := range plain {
		if sooner[i].customer.FloorID == floor {
			if sooner[i].expected > plain[i].expected {
				t.Fatal("a better way came later")
			}
			earlier = earlier || sooner[i].expected < plain[i].expected
		}
	}
	if !earlier {
		t.Fatal("a better way didn't bring it sooner")
	}
	first := int64(0)
	for day := int64(2); day <= betterWayMost+1; day++ {
		if b.betterWay(floor, day) && !b.betterWay(floor, day-1) {
			first = day
		}
	}
	other := ch.customer.Helpers
	if len(other) == 0 {
		other = []string{ch.supplier.carriers[0]}
	}
	if words, ok := b.betterWayWords(keeper, other[0], first); !ok || !strings.Contains(words, "sooner") {
		t.Fatalf("the keeper doesn't mention the better way on day %d: %q", first, words)
	}
	if _, ok := b.betterWayWords(keeper, "town/player", first); ok {
		t.Fatal("the keeper told the helper about their own help")
	}
	if _, ok := b.betterWayWords(keeper, other[0], first+1); ok {
		t.Fatal("the keeper mentions the better way every day")
	}

	// Another pair of hands, on a held-up day after a bad week.
	b.Quests = nil
	for day := int64(8); day < 2000; day++ {
		for _, c := range b.supplyChainsOn(day) {
			if !b.extraHands(c.customer, day) || b.breakOn(c.customer, day) != breakLate || len(c.supplier.carriers) < 2 {
				continue
			}
			if c.broken != "" || c.minute != c.expected {
				continue // No other pair of hands on shift then: allowed.
			}
			t.Logf("day %d: %s's %s brought by another pair of hands, %s", day, c.supplier.kind, c.goods, b.Entities[c.carrier].Name)
			return
		}
	}
	t.Fatal("no link took on another pair of hands")
}

// TestSupplyLinksAsData: a pack's list of links decides who supplies whom
// (the plan's step 5), the base list passes its own checks, and a bad link
// is turned away.
func TestSupplyLinksAsData(t *testing.T) {
	t.Parallel()
	if err := checkList("supply_links", supplyLinks, func(l SupplyLink) string { return l.ID }, validSupplyLink); err != nil {
		t.Fatal("the base links:", err)
	}
	base := townWith(t, 42, TownLarge, 0, -1, nil).town
	chains := base.supplyChainsOn(1)
	if len(chains) == 0 {
		t.Fatal("no chains to start from")
	}
	// Turn a chain round: its customer now supplies its supplier. The first
	// few are tried, since some pairs turned round share no open hours, as a
	// pub supplying a fishmonger that has shut before it opens.
	var from, to *Business
	var c *Coordinator
	var got []supplyChain
	for _, ch := range chains[:min(6, len(chains))] {
		from, to = ch.customer, base.businessOn(ch.supplier.floor)
		if to == nil || len(from.Helpers) == 0 {
			continue
		}
		link := SupplyLink{ID: "turned-round", Customer: to.Kind, Supplier: from.Kind, Goods: "crate of oddments"}
		lists, err := ComposeContent([]Pack{{Ref: PackRef{"links", 1}, SupplyLinks: &ListEdit[SupplyLink]{Mode: ListReplace, Entries: []SupplyLink{link}}}})
		if err != nil {
			t.Fatal(err)
		}
		c = townWith(t, 42, TownLarge, 0, -1, lists)
		if got = c.town.supplyChainsOn(1); len(got) > 0 {
			break
		}
	}
	if len(got) == 0 {
		t.Fatal("no pack's link made a chain")
	}
	for _, ch := range got {
		if ch.customer.Kind != to.Kind || ch.supplier.kind != from.Kind || ch.goods != "crate of oddments" {
			t.Fatalf("a chain not in the pack: %s → %s, %s", ch.supplier.kind, ch.customer.Kind, ch.goods)
		}
	}
	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore:", c.town.Validate())
	}
	for _, bad := range []SupplyLink{
		{ID: "no-goods", Customer: "pub", Supplier: "brewery"},
		{ID: "itself", Customer: "pub", Supplier: "pub", Goods: "cask"},
		{ID: "braces", Customer: "pub", Supplier: "brewery", Goods: "{cask}"},
		{ID: "workplace-goods", Customer: "pub", Supplier: workplaceSource, Goods: "loaf"},
	} {
		if _, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, SupplyLinks: &ListEdit[SupplyLink]{Entries: []SupplyLink{bad}}}}); err == nil {
			t.Fatal("a bad link was let in:", bad.ID)
		}
	}
}

// TestBreadChain: the town's own workplace gets its flour or eggs like any
// business, taken in by its hands; on the day after it went without, it
// has nothing to send on, and its hands say so.
func TestBreadChain(t *testing.T) {
	t.Parallel()
	// A day the chain runs: a carrier with the day off means nothing comes,
	// which TestSupplyChainsBreak checks.
	var c *Coordinator
	var b *Town
	var flour *supplyChain
	for seed := int64(1); flour == nil && seed < 200; seed++ {
		if len(villageAt(t, Easy, seed).town.WorkplaceInputs) == 0 {
			continue // A quick look: the same seed has the same workplace at any size.
		}
		c = townWith(t, seed, TownLarge, 0, -1, nil)
		b = c.town
		sendsOn := slices.ContainsFunc(b.supplyChainsOn(3), func(ch supplyChain) bool { return ch.supplier.kind == workplaceSource }) // Someone it supplies.
		for _, ch := range b.supplyChainsOn(1) {
			if ch.customer.Kind == workplaceSource && ch.broken == "" && !b.offWork(ch.carrier, 1) && sendsOn {
				flour = &ch
			}
		}
	}
	if flour == nil {
		t.Fatal("the workplace has no running supply")
	}
	t.Logf("%s → the workplace: %s, carried by %s at %02d:%02d", flour.supplier.kind, flour.goods, b.Entities[flour.carrier].Name, flour.minute/60, flour.minute%60)
	id := fmt.Sprintf("%s/delivery-1-%s", url.PathEscape(b.WorldID), url.PathEscape(b.InteriorID))
	for minute := range 12 * 60 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("p-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if item, ok := c.town.Entities[id]; ok && item.Gone {
			break
		}
	}
	b = c.town
	if item, ok := b.Entities[id]; !ok || !item.Gone || slices.ContainsFunc(b.Shortages, func(s Shortage) bool { return s.Floor == b.InteriorID && s.Goods == flour.goods }) {
		t.Fatalf("the %s never reached the workplace (sent %v, %+v, at %d), gone %v, shortages %+v, workplace %s", flour.goods, ok, b.Entities[id].Placement, b.ClockMinute(c.clock.Tick()), b.Entities[id].Gone, slices.DeleteFunc(slices.Clone(b.Shortages), func(s Shortage) bool { return s.Floor != b.InteriorID && s.Other != b.InteriorID }), b.InteriorID)
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore:", b.Validate())
	}
	// Went without yesterday: nothing to send on today.
	b.WorkplaceWentWithout = 2
	sends := 0
	for _, ch := range b.supplyChainsOn(3) {
		if ch.supplier.kind == workplaceSource {
			sends++
			if ch.broken != breakShort {
				t.Fatalf("the workplace sent %s to %s with nothing to make it with", ch.goods, ch.customer.Kind)
			}
		}
	}
	if sends == 0 {
		t.Fatal("the workplace sends nothing on")
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore:", b.Validate())
	}
}

// Each kind of workplace takes in its own things and sends what it makes to
// its own customers, from the catalog (workplace_input, workplace_customer):
// a workplace its flour, a confectionery its sugar, never a restaurant's
// baking tins (full-town-cleanup.md, step 3, part 4, piece 3).
func TestEachWorkplaceHasItsOwnSupplies(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := int64(1); seed <= 60 && len(seen) < 3; seed++ {
		c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		if seen[b.InteriorKind] {
			continue
		}
		if len(b.WorkplaceInputs) == 0 && len(b.WorkplaceCustomers) == 0 {
			continue // Only the places that cook have rows of their own (workplace_input).
		}
		seen[b.InteriorKind] = true
		if len(b.WorkplaceInputs) == 0 || len(b.WorkplaceCustomers) == 0 {
			t.Fatal(seed, b.InteriorKind, "half its supplies")
		}
		// Its crate starts with its own stock, as heavy as its range allows (workplace_stock).
		if st := b.Entities["town/stock"]; st.Name != b.Stock.Name || st.Weight < b.Stock.WeightLeast || st.Weight > b.Stock.WeightMost ||
			b.making().Verb != "knead" && st.Name == "sack of flour" {
			t.Fatal(seed, b.InteriorKind, st)
		}
		// Its tool is its kind's own, written with spaces: a workplace's rolling pin (furnishings.sql).
		if tool := b.Entities[b.startingUtensilID()].Name; tool == "" || strings.Contains(tool, "_") ||
			strings.Contains(tool, "{") {
			t.Fatal(seed, b.InteriorKind, tool)
		}
		links := b.supplyLinkList()
		for _, in := range b.WorkplaceInputs {
			if !slices.Contains(links, SupplyLink{"workplace-from-" + in.Supplier, workplaceSource, in.Supplier, in.Goods}) {
				t.Fatal(seed, b.InteriorKind, in)
			}
		}
		for _, l := range links {
			if l.Customer == workplaceSource && !slices.ContainsFunc(b.WorkplaceInputs, func(in catalog.SupplyInput) bool { return in.Goods == l.Goods }) {
				t.Fatal(seed, b.InteriorKind, "takes in baking tins")
			}
		}
	}
	if len(seen) < 2 {
		t.Fatal("every seed tried has the same workplace:", seen)
	}
}

// Townsfolk who hear a keeper's delivery is held up offer, by how warm they
// are, fetch it from the supplier and hand it over, and are thanked as the
// player would be (chain_helpers.go). Who's in a shop at that moment is luck,
// so this stands warm people with time to spare in the shop, and leaves the
// rest to them. The save restores.
func TestTownsfolkLendAHand(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	const player = "town/player"
	b := c.town
	var late supplyChain
	day := int64(0)
	for d := int64(2); d < 40 && day == 0; d++ {
		for _, x := range b.supplyChainsOn(d) {
			if x.broken == breakLate && b.townsperson(x.customer.Worker) && !b.offWork(x.customer.Worker, d) && b.noticedAt(x)+120 < x.until {
				late, day = x, d
				break
			}
		}
	}
	if day == 0 {
		t.Fatal("no delivery is ever late")
	}
	c.clock.tick = tickAt(day, late.expected-60)
	b.now = c.clock.tick
	var spare []string
	for _, id := range b.grownTownsfolk() {
		if !worksAt(late.customer, id) && b.offWork(id, day) && len(spare) < 8 {
			spare = append(spare, id)
			withTraits(b, id, func(e *SpatialEntity) { e.Warm, e.Strength = maxStat, maxStat })
		}
	}
	keeper := late.customer.Worker
	helper := ""
	for i := range 6 * 60 {
		if helper == "" { // Still about the shop, all of them, with its keeper in.
			for _, id := range append([]string{keeper}, spare...) {
				withTraits(c.town, id, func(e *SpatialEntity) { e.Placement = Placement{Cell: c.town.counterOf(late.customer)} })
			}
		}
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("w-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		for _, d := range c.town.Deliveries {
			if d.To == late.customer.FloorID && slices.Contains(spare, d.Helper) {
				helper = d.Helper
			}
		}
		if q := slices.IndexFunc(c.town.Quests, func(q Quest) bool { return q.ID == deliveryRequestID(late.customer.FloorID, day) }); q >= 0 && c.town.Quests[q].DoneBy != "" {
			t.Log("day", day, c.town.Quests[q].DoneBy, "fetched the", c.town.Quests[q].Want, "after", i, "minutes")
			if c.town.Quests[q].DoneBy != helper {
				t.Fatal("thanked the wrong one", helper, c.town.Quests[q])
			}
			if !restores(t, c.town, c) {
				t.Fatal("doesn't restore:", c.town.Validate())
			}
			return
		}
	}
	t.Fatal("no townsperson lent a hand", helper, c.town.Deliveries)
}
