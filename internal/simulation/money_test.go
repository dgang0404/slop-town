// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// TestMoneyAndWages checks the first step of money (docs/plans/money.md) in
// a large town: the currency is the seed's pick from the list; every adult
// has a purse and every child a little pocket money; every business and the
// workplace has a fund; a day's wages move money from funds to the people who
// worked, and only to them, so the town's total never changes; counting
// gives the exact amount; and the save restores.
func TestMoneyAndWages(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	if !slices.Contains(currencies, b.currency()) && b.currency() != dollars { // A Midwest town's are dollars (region.go).
		t.Fatal("currency not from the list:", b.currency())
	}
	total := func() int64 {
		n := b.WorkplaceMoney
		for _, e := range b.Entities {
			n += e.Money
		}
		for _, bz := range b.Businesses {
			n += bz.Money
		}
		return n
	}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		least, most := int64(purseLeast), int64(purseMost)
		if b.isChild(id) {
			least, most = pocketLeast, pocketMost
		}
		if e.Money < b.coins(least) || e.Money > b.coins(most) {
			t.Fatalf("%s starts with %d", e.Name, e.Money)
		}
	}
	for _, bz := range b.Businesses {
		if b.isWorkplace(&bz) {
			continue // Its money is WorkplaceMoney.
		}
		if bz.Money < b.coins(fundLeast) || bz.Money > b.coins(fundMost) {
			t.Fatal("a business starts with", bz.Money)
		}
	}
	start := total()
	before := map[string]int64{}
	for id, e := range b.Entities {
		before[id] = e.Money
	}
	for minute := int64(0); minute < minutesPerDay; minute++ {
		b.payWages(minutesPerDay - dayStartMinute + minute) // Day 1, from midnight.
	}
	if total() != start {
		t.Fatalf("money appeared or vanished: %d, then %d", start, total())
	}
	paid, unpaid := 0, 0
	for id, e := range b.Entities {
		earned := e.Money - before[id]
		_, _, _, _, shifts := b.workShiftOf(id)
		works := shifts || b.role(id) != "" && !slices.Contains(tableRoles, b.role(id))
		switch {
		case earned < 0 || earned > 0 && !works || id == b.playerID() && earned != 0:
			t.Fatalf("%s earned %d without working", e.Name, earned)
		case earned > 0:
			paid++
		case works:
			unpaid++ // A day off.
		}
	}
	t.Logf("%d paid a day's wage, %d off; the currency is %s", paid, unpaid, b.currency().Many)
	if paid < 20 {
		t.Fatal("too few paid")
	}
	if words := b.MoneyWords(b.playerID()); !strings.HasPrefix(words, "You count your money: ") || !strings.Contains(words, b.amount(b.Entities[b.playerID()].Money)) {
		t.Fatal(words)
	}
	if !restores(t, b, c) {
		t.Fatal("doesn't restore:", b.Validate())
	}
}

// TestShopsAndSales plays most of a working day in a large town (money step
// 2): shops put out their wares at opening, townsfolk buy some of them,
// deliveries restock shops and pay their suppliers, and wages are paid, with
// the town's total money unchanged throughout. Then the player buys
// something in an open shop, is refused taking another without paying, and
// sees what's for sale; and the save restores.
func TestShopsAndSales(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	total := func(b *Town) int64 { return b.moneyTotal() }
	start := total(c.town)
	const player = "town/player"
	wait := func(from, to int) {
		for i := from; i < to; i++ {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("w-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
	}
	wait(0, 4*60) // To about eleven.
	b := c.town
	b.now = c.clock.Tick()
	var r Result
	// Nobody goes hungry: with no money, a meal at a café or the like is
	// on the town, once a day.
	b = c.town
	var cafe *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; slices.Contains(freeMealKinds, bz.Kind) && b.shopOpen(bz, b.now) && b.staffedNow(bz) {
			cafe = bz
			break
		}
	}
	if cafe == nil {
		t.Fatal("no open café or the like")
	}
	var meal catalog.Ware
	for _, w := range b.waresOf(cafe) {
		if w.Food {
			meal = w
		}
	}
	b.putOut(cafe, meal, 2)
	broke := b.Entities[player]
	purse := broke.Money
	cafe.Money += purse // Kept for them meanwhile, so the total holds.
	broke.Money = 0
	b.Entities[player] = broke
	moveTo(b, player, Placement{Cell: b.counterOf(cafe)})
	meals := b.stockOf(cafe)[meal.Name]
	for id, e := range b.Entities {
		if e.Placement.HolderID == player {
			moveTo(b, id, Placement{Cell: b.counterOf(cafe)}) // Free hands.
		}
	}
	r = c.Submit(player, spatialProposal(c, "free", ActionBuy, ActionArgs{Target: meals[0]}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "on the town") {
		t.Fatal("no free meal:", r)
	}
	r = c.Submit(player, spatialProposal(c, "free-again", ActionBuy, ActionArgs{Target: meals[1]}))
	if r.Status == "accepted" {
		t.Fatal("a second free meal the same day")
	}
	if total(c.town) != start {
		t.Fatal("a free meal made or lost money")
	}
	b = c.town
	cafe = b.businessOn(cafe.FloorID)
	cafe.Money -= purse
	given := b.Entities[player]
	given.Money = purse
	b.Entities[player] = given
	wait(4*60, 9*60) // To about four o'clock.
	b = c.town
	if total(b) != start {
		t.Fatalf("money appeared or vanished: %d, then %d", start, total(b))
	}
	sold, onSale := 0, 0
	for _, e := range b.Entities {
		if e.ForSale != "" {
			onSale++
		}
	}
	for id, e := range b.Entities {
		if strings.HasPrefix(id, "town/ware-") && e.Gone {
			sold++
		}
	}
	t.Logf("%d wares put out, %d bought by townsfolk, %d still for sale", b.WaresMade, sold, onSale)
	if b.WaresMade < 30 || sold == 0 || onSale == 0 {
		t.Fatal("shops didn't stock or sell")
	}

	// The player buys at a shop that's open and staffed.
	b.now = c.clock.Tick()
	var shop *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; b.shopOpen(bz, b.now) && b.staffedNow(bz) && len(b.stockOf(bz)) > 0 {
			shop = bz
			break
		}
	}
	if shop == nil {
		t.Fatal("no open shop with stock")
	}
	stock := b.stockOf(shop)
	name := slices.Sorted(maps.Keys(stock))[0]
	moveTo(b, player, Placement{Cell: b.counterOf(shop)})
	withTraits(b, player, func(e *SpatialEntity) { beenToToilet(e, b.now-int64(toiletTakes.most)) }) // They've waited all day: not weaker for it.
	if words := b.forSaleWords(b.counterOf(shop), b.now); !strings.Contains(words, name) {
		t.Fatal("look doesn't say what's for sale:", words)
	}
	price, had, till := b.priceOf(shop, name, townDay(b.now)), b.Entities[player].Money, shop.Money
	ref := stock[name][0]
	scene := Scene{Observation: Observation{ObserverID: player}, tick: c.clock.Tick()}
	if quote := b.ShopQuote(scene, ref); quote != b.amount(price) {
		t.Fatalf("shelf price %q, expected %q", quote, b.amount(price))
	}
	// A visible worker on a break can't sell, unless another can cover.
	pauses := map[string]Pause{}
	for _, id := range b.peopleOn(shop.FloorID) {
		if b.employedAt(shop, id) {
			e := b.Entities[id]
			pauses[id] = e.Pause
			e.Pause = Pause{For: ActionRest, Until: scene.tick + 2}
			b.Entities[id] = e
		}
	}
	if quote := b.ShopQuote(scene, ref); !strings.Contains(quote, b.counterWait()) || !strings.Contains(quote, b.amount(price)) {
		t.Fatal("unattended shelf:", quote)
	}
	if _, err := b.buy(player, b.Entities[player], ref); err == nil || b.Entities[player].Money != had || shop.Money != till {
		t.Fatal("sale without anyone serving")
	}
	for id, pause := range pauses {
		e := b.Entities[id]
		e.Pause = pause
		b.Entities[id] = e
	}
	r = c.Submit(player, spatialProposal(c, "buy", ActionBuy, ActionArgs{Target: stock[name][0]}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "You buy the "+name) {
		t.Fatal(r)
	}
	b = c.town
	shop = b.businessOn(shop.FloorID)
	if b.Entities[stock[name][0]].Placement.HolderID != player || b.Entities[player].Money != had-price || shop.Money < till+price-b.taxOn(price) { // Less the tax (taxes.go).
		t.Fatal("the money or the thing didn't change hands")
	}
	if len(stock[name]) > 1 {
		r := c.Submit(player, spatialProposal(c, "take", ActionTake, ActionArgs{Target: stock[name][1]}))
		if r.Status == "accepted" {
			t.Fatal("took something for sale without paying")
		}
	}
	if total(c.town) != start {
		t.Fatal("buying made or lost money")
	}

	if !restores(t, c.town, c) {
		t.Fatal("doesn't restore:", c.town.Validate())
	}
}
