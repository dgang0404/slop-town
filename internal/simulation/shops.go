// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Shops (docs/plans/money.md, step 2). In a town with money, each street
// business sells what the catalog lists for its kind (the shop_ware table),
// as real things on its counter:
//   - Stock. Each morning, at opening, a shop puts out a seeded two to four
//     of each of its wares, made or kept itself. Each delivery it takes in
//     adds a seeded one to three more of each. What's left at closing stays
//     for tomorrow, up to a seeded shelf's worth.
//   - Prices. Each ware's price is drawn by the seed from its range, once
//     for the town. On a day its delivery didn't come, a shop puts its
//     prices up by a seeded tenth to three tenths.
//   - Buying. "buy NAME" in an open shop, with someone working there, pays
//     the shop and puts the thing in the buyer's hands. A shop that has
//     sold out of something has none to sell. Taking something that's for
//     sale without paying is refused: the law isn't watching shops yet.
//   - Townsfolk buy too. Someone who spends an outing in a shop may buy
//     something they can afford, keeping some money back; it goes home with
//     them and out of the story.
//   - A delivery is a sale. A shop that takes in its delivery pays its
//     supplier for it.
//   - Looking. In a shop, look says what's for sale and for how much.
//
// Money only goes round: from the shops as wages, back to them in sales,
// and between them for deliveries.

// ActionBuy buys something for sale within the shop.
const ActionBuy ActionKind = "buy"

const (
	stockLeast, stockMost       = 2, 4   // Of each ware put out at opening.
	restockLeast, restockMost   = 1, 3   // Of each ware a delivery adds.
	shelfMost                   = 8      // Of each ware a shop keeps at most.
	waresOnATile                = 3      // The most wares the map shows on the counter's square.
	dearerLeast, dearerMost     = 10, 30 // In a hundred, on a day without its delivery.
	deliveryLeast, deliveryMost = 20, 60 // What a shop pays its supplier for a delivery.
)

// Seeded: each draws its own (seeded_number.go).
var (
	shopperKeeps  = seededNumber{"shopper keeps", 10, 30} // What a shopper keeps back.
	shopperBuysIn = seededNumber{"shopper buys in", 2, 4} // Townsfolk in a shop buy one time in this many.
)

var shopPhraseIDs = []string{"shop-for-sale", "shop-bought", "fail-not-for-sale", "fail-nobody-to-pay", "fail-too-dear", "fail-take-for-sale", "shop-on-the-town"}

// waresOf is what this business sells.
func (b *Town) waresOf(bz *Business) []catalog.Ware {
	if bz == nil || !b.hasMoney() || bz.Kind == villageHallKind && !b.jumbleOn(bz, b.now) {
		return nil // The hall only sells at its jumble sale (hall_jumble.go).
	}
	var wares []catalog.Ware
	for _, w := range b.CatalogWares {
		if w.Kind == bz.Kind || w.Kind == manorKind && b.hostsDining(bz) || (b.isWorkplace(bz) && b.InteriorKind == w.Kind && (b.plantTrade(bz) != "" || b.InteriorKind == "builders-yard")) {
			wares = append(wares, w)
		}
	}
	wares = append(wares, b.marketWares(bz)...) // market.go
	return append(wares, b.dishesAt(bz)...)     // What a dining room makes of the town's crops (dining.go).
}

// sundries are things the base game's hobbies need. Every town can buy them.
var sundries = []string{petFood, "bug net", "bug jar"}

// stockSundries has one of the street's shops sell each sundry that none of
// them would stock by its kind: sooner a shop that doesn't sell food.
func (b *Town) stockSundries() {
	var shops, dry []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		wares := b.waresOf(bz)
		if b.notShop(bz) || bz.Kind == villageHallKind || bz.Kind == marketKind || len(wares) == 0 {
			continue
		}
		shops = append(shops, bz.Kind)
		if !slices.ContainsFunc(wares, func(w catalog.Ware) bool { return w.Food }) {
			dry = append(dry, bz.Kind)
		}
	}
	if len(dry) > 0 {
		shops = dry
	}
	for _, name := range sundries {
		at := slices.IndexFunc(b.CatalogWares, func(w catalog.Ware) bool { return w.Name == name })
		if at < 0 || len(shops) == 0 || slices.ContainsFunc(b.Businesses, func(bz Business) bool {
			return !b.notShop(&bz) && slices.ContainsFunc(b.waresOf(&bz), func(w catalog.Ware) bool { return w.Name == name })
		}) {
			continue
		}
		w := b.CatalogWares[at]
		w.Kind = shops[seededSample(b.Seed, "shop/sundry/"+name, 0)%uint64(len(shops))]
		b.CatalogWares = append(slices.Clip(b.CatalogWares), w)
	}
}

// priceOf is what a ware costs at this shop today.
func (b *Town) priceOf(bz *Business, name string, day int64) int64 {
	for _, w := range b.waresOf(bz) {
		if w.Name != name {
			continue
		}
		price := b.coinsBetween("shop/price/"+bz.FloorID+"/"+name, 0, w.Least, w.Most)
		if slices.ContainsFunc(b.Shortages, func(s Shortage) bool { return s.Floor == bz.FloorID && s.Day == day && !s.Short }) {
			up := dearerLeast + int64(seededSample(b.Seed, "shop/dearer/"+bz.FloorID, uint64(day))%(dearerMost-dearerLeast+1))
			price += max(1, price*up/100)
		}
		return price
	}
	if bz.Kind == villageHallKind {
		return b.jumblePrice(name) // Something handed in (hall_jumble.go).
	}
	return 0
}

// priceFor is what a ware costs this buyer at this shop today: the shop's
// price, less what they haggled off it today (loops.go).
func (b *Town) priceFor(id string, bz *Business, name string, day int64) int64 {
	price := b.priceOf(bz, name, day)
	if h := b.Entities[id].Haggled; h != nil && h.Shop == bz.FloorID && h.Ware == name && h.Day == day && price > 1 {
		price = max(1, price-max(1, price*int64(h.Off)/100))
	}
	return price
}

// shopOpen reports whether a business is open at this tick.
func (b *Town) shopOpen(bz *Business, tick int64) bool {
	k, minute := b.kindOf(bz), b.ClockMinute(tick)
	return !bz.Shut && !b.closedForAWhile(bz) && !b.rainedOff(bz, tick) && !b.iceShut(bz, tick) && minute >= int64(k.Opens*60) && minute < int64(b.troubleCloses(bz, k.Closes)*60) // trouble.go
}

// counterOf is where a shop's wares are put out.
func (b *Town) counterOf(bz *Business) CellPosition {
	if counter, ok := b.Entities[bz.FloorID+"/counter"]; ok {
		return counter.Placement.Cell
	}
	return bz.Entry
}

// stockOf is what a shop has for sale now, by ware, as entity IDs.
func (b *Town) stockOf(bz *Business) map[string][]string {
	stock := map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if e := b.Entities[id]; e.ForSale == bz.FloorID && !e.Gone && e.Placement.HolderID == "" {
			stock[e.wareName()] = append(stock[e.wareName()], id)
		}
	}
	return stock
}

// putOut adds up to n of a ware to a shop's counter, as far as its shelf holds.
func (b *Town) putOut(bz *Business, w catalog.Ware, n int) {
	have := len(b.stockOf(bz)[w.Name])
	for range min(n, shelfMost-have) {
		b.WaresMade++
		id := fmt.Sprintf("%s/ware-%d", url.PathEscape(b.WorldID), b.WaresMade)
		b.Entities[id] = SpatialEntity{Name: w.Name, Kind: Item, Portable: true, Food: w.Food && b.eats(), Drink: w.Drink && b.eats(), ForSale: bz.FloorID,
			Placement: Placement{Cell: b.counterOf(bz)}}
		b.nameWare(id)
		b.readyToPlay(id) // carried_music.go
		if heavy := instrumentWeights[w.Name]; heavy > 0 {
			thing := b.Entities[id]
			thing.Weight = heavy
			b.Entities[id] = thing
		}
	}
}

// shopRounds puts out each shop's stock at opening and lets townsfolk in
// the shops buy. Called each minute (changes.go).
func (b *Town) shopRounds(tick int64) {
	if !b.hasMoney() {
		return
	}
	day, minute := townDay(tick), b.ClockMinute(tick)
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		b.clearJumble(bz, minute) // hall_jumble.go
		if b.isWorkplace(bz) && b.plantTrade(bz) == "" && b.InteriorKind != "builders-yard" || bz.Shut || minute != int64(b.kindOf(bz).Opens*60) {
			continue
		}
		if b.checkTrouble(bz, day); b.closedForAWhile(bz) { // The keeper's look at the till (trouble.go).
			continue
		}
		local := b.plantTrade(bz) != ""
		if local {
			b.openBuckets(bz, day)
		}
		b.wipeMenu(bz, day) // dining.go
		b.clearMarket(bz, day)
		for _, w := range b.waresOf(bz) {
			if !b.onMenu(bz, w, day) || local && b.planted(w.Name) {
				continue
			}
			b.putOut(bz, w, stockLeast+int(seededSample(b.Seed, "shop/stock/"+bz.FloorID+"/"+w.Name, uint64(day))%(stockMost-stockLeast+1))+b.marketExtra(bz, day))
		}
	}
	b.shoppersBuy(tick)
	b.stallRounds(tick) // market_stall.go
}

// restock adds a delivery's worth to a shop, and the shop pays whoever sent
// it, and the goods yard if its carter brought it. extra is more or less of
// each ware, by how it was packed and put out (chain_parts.go).
func (b *Town) restock(bz *Business, day int64, d Delivery, extra int) {
	if !b.hasMoney() {
		return
	}
	local := b.plantTrade(bz) != ""
	if local {
		b.fillBuckets(bz, day)
	}
	for _, w := range b.waresOf(bz) {
		if !b.onMenu(bz, w, day) || local && b.planted(w.Name) {
			continue
		}
		b.putOut(bz, w, restockLeast+int(seededSample(b.Seed, "shop/restock/"+bz.FloorID+"/"+w.Name, uint64(day))%(restockMost-restockLeast+1))+extra)
	}
	from, _, ok := b.supplierOn(bz, day)
	if !ok {
		return
	}
	fund := &b.WorkplaceMoney
	if s := b.businessOn(cmp.Or(d.From, from.floor)); s != nil {
		fund = &s.Money
	}
	payer := b.wageFund(bz) // A place the town keeps pays from the council's budget (public_pay.go).
	price := min(*payer, b.coinsBetween("shop/delivery-price/"+bz.FloorID, 0, deliveryLeast, deliveryMost))
	*payer -= price
	*fund += price
	b.payCarriage(d, payer, price) // goods_yard.go
}

// shoppersBuy lets townsfolk who are in an open shop, off work, buy
// something now and then: the seed decides, once for each visit.
func (b *Town) shoppersBuy(tick int64) {
	day := townDay(tick)
	open := map[string]*Business{}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; (!b.isWorkplace(bz) || b.plantTrade(bz) != "" || b.InteriorKind == "builders-yard") && b.shopOpen(bz, tick) {
			open[bz.FloorID] = bz
		}
	}
	people, stocks := map[string][]string{}, map[string]map[string][]string{}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) { // One pass over the town.
		e := b.Entities[id]
		switch {
		case e.Kind == Actor && e.Placement.HolderID == "" && open[e.Placement.Cell.FloorID] != nil:
			people[e.Placement.Cell.FloorID] = append(people[e.Placement.Cell.FloorID], id)
		case e.ForSale != "" && !e.Gone && e.Placement.HolderID == "" && open[e.ForSale] != nil:
			if stocks[e.ForSale] == nil {
				stocks[e.ForSale] = map[string][]string{}
			}
			stocks[e.ForSale][e.wareName()] = append(stocks[e.ForSale][e.wareName()], id)
		}
	}
	for _, floor := range slices.Sorted(maps.Keys(people)) {
		bz, stock := open[floor], stocks[floor]
		if len(stock) == 0 || !slices.ContainsFunc(people[floor], func(id string) bool { return b.serves(bz, id, tick) }) {
			continue
		}
		names := slices.Sorted(maps.Keys(stock))
		for _, id := range people[floor] {
			e := b.Entities[id]
			if id == b.playerID() || b.barred(id, bz, tick) || b.employedAt(bz, id) || !e.aware() || e.Dead || b.ShoppedDay[id] == day+1 {
				continue
			}
			b.ordersOne(bz, id, tick) // music_orders.go
			if b.sexShop(bz) && !b.grownForToys(id) {
				continue
			}
			b.shopped(id, day)
			if b.askForLoan(id, people[floor], tick) { // loans.go
				e = b.Entities[id]
			}
			if e.Hungry && b.feed(id, &e, bz, stock, names, tick) {
				continue // A free meal, eaten there.
			}
			if b.buyIce(id, &e, bz, stock, tick) {
				continue // Eaten there (ice_cream.go).
			}
			collector := b.bugFeeling(id) == bugsLoved
			needPet := b.hasPet(id) && len(stock[petFood]) > 0 && b.petSupply(id) == ""
			flowers := ""
			if b.plantTrade(bz) == "florist" && b.flowerShopping(id, tick) {
				flowers = b.pickFlower(id, bz, stock, day)
			}
			needed := "" // What presses most on them (shop_needs.go).
			if flowers == "" && !needPet && !collector {
				keep := b.moneyKeptBack(id)
				needed = b.neededWare(id, bz, names, day, func(name string, price int64, staple bool) bool {
					return len(stock[name]) > 0 && (e.Money >= price && staple || e.Money-price >= keep)
				})
			}
			if flowers == "" && !needPet && !collector && needed == "" && seededSample(b.Seed, "shop/buys/"+id, uint64(day))%uint64(b.numberOf(id, shopperBuysIn)) != 0 {
				continue
			}
			name := names[seededSample(b.Seed, "shop/what/"+id, uint64(day))%uint64(len(names))]
			if needed != "" {
				name = needed
			} else if needPet {
				name = petFood
			} else if flowers != "" {
				name = flowers
			} else if collector {
				net, jar := b.bugKit(id)
				if !jar && len(stock["bug jar"]) > 0 {
					name = "bug jar"
				} else if !net && len(stock["bug net"]) > 0 {
					name = "bug net"
				} else if bugTool(name) || seededSample(b.Seed, "shop/buys/"+id, uint64(day))%uint64(b.numberOf(id, shopperBuysIn)) != 0 {
					continue
				}
			} else if bugTool(name) {
				continue
			}
			if b.toyWare(name) && !b.wantsToys(id) {
				continue // A toy is bought only by someone whose nature wants one.
			}
			if _, weapon := armOf(name); (weapon || name == lockpick) && name != needed {
				continue // Not bought on a whim (brawl_arms.go).
			}
			if !b.wantsMusic(id, name) {
				continue // music_shop.go
			}
			if !needPet && name == petFood {
				continue
			}
			kept := slices.Contains(Instruments, name) || bugTool(name) || name == petFood || b.planted(name) || b.keptBought(bz, name) || name == needed && len(homeProjects[name]) > 0 || b.playsOnTheWay(name) // Carried, not taken straight home.
			if kept && (len(stock[name]) == 0 || b.canCarryThing(id, stock[name][0], b.Entities[stock[name][0]], false) != nil) {
				continue
			}
			price := b.priceFor(id, bz, name, day)
			if (name != needed || e.Money < price) && e.Money-price < b.moneyKeptBack(id) || len(stock[name]) == 0 {
				continue
			}
			item := stock[name][0]
			stock[name] = stock[name][1:]
			e.Money -= price
			b.takeSale(bz, price) // taxes.go
			b.Entities[id] = e
			b.keepPokerPurse(id, -price)
			sold := b.Entities[item]
			b.rememberSale(bz, id, name, tick)
			b.gotMusic(id, name) // music_shop.go
			if b.planted(name) {
				b.note(id, "plant_purchase", EventPayload{Shop: floor, Target: item, Body: name, Delta: price})
			}
			sold.ForSale = ""
			if kept {
				sold.Placement = Placement{HolderID: id}
				sold = b.cutFlower(sold, item, tick)
				b.Entities[item] = sold
				b.boughtFor(id, item, bz, day) // A gift remembers who it's for (shop_needs.go).
				continue
			}
			b.Entities[item] = sold
			b.makeGone(item) // Taken home, and out of the story.
		}
	}
}

// shopped notes that someone has been in a shop today, so the seed decides
// once a day whether they buy.
func (b *Town) shopped(id string, day int64) {
	if b.ShoppedDay == nil {
		b.ShoppedDay = map[string]int64{}
	}
	b.ShoppedDay[id] = day + 1
}

// peopleOn is everyone on a floor. Not for every minute: it looks at everyone.
func (b *Town) peopleOn(floor string) []string {
	var ids []string
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if e := b.Entities[id]; e.Kind == Actor && e.Placement.HolderID == "" && e.Placement.Cell.FloorID == floor {
			ids = append(ids, id)
		}
	}
	return ids
}

// Someone can be in sight and still away from the counter.
func (b *Town) staffedNow(bz *Business) bool {
	for _, id := range b.idsOfKind(Actor) {
		e := b.Entities[id]
		if e.Placement.HolderID == "" && e.Placement.Cell.FloorID == bz.FloorID && b.serves(bz, id, b.now) {
			return true
		}
	}
	return false
}

func (b *Town) counterWait() string {
	return b.phrase("shop-counter-wait", "Nobody is serving just now. Try again in a little while.")
}

// ShopQuote uses the same next minute as AvailableActionsAt. The shelf
// shows what this buyer would pay and whether anyone is serving, never
// where a missing worker went or how long they'll be away.
func (b Town) ShopQuote(scene Scene, ref string) string {
	b.now = scene.tick + 1
	return b.shopQuote(scene.ObserverID, ref)
}

func (b *Town) shopQuote(id, ref string) string {
	item := b.Entities[ref]
	if item.ForSale == "" || item.Gone || item.Placement.HolderID != "" || b.Entities[id].Placement.Cell.FloorID != item.ForSale {
		return ""
	}
	bz := b.businessOn(item.ForSale)
	if bz == nil || b.barred(id, bz, b.now) || b.sexShop(bz) && !b.grownForToys(id) {
		return ""
	}
	day := townDay(b.now)
	price := b.priceFor(id, bz, item.wareName(), day)
	if b.freeMeal(id, b.Entities[id], bz, item, price, day) {
		price = 0
	}
	quote := b.amount(price)
	if !b.staffedNow(bz) {
		quote += ". " + b.counterWait()
	}
	return quote
}

// buy plans buying something for sale in the shop the actor is in.
func (b *Town) buy(actorID string, actor SpatialEntity, itemID string) (spatialEffect, *actionFailure) {
	item := b.Entities[itemID]
	bz := b.businessOn(item.ForSale)
	if item.Kind != Item || bz == nil || item.Placement.HolderID != "" || actor.Placement.Cell.FloorID != bz.FloorID {
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-not-for-sale", "That isn't for sale here.")
	}
	if b.barred(actorID, bz, b.now) {
		return spatialEffect{}, b.turnedAway(actorID)
	}
	if b.sexShop(bz) && !b.grownForToys(actorID) {
		return spatialEffect{}, b.actionFail("refused", "fail-toys-grown", "That's for grown-ups.")
	}
	if !b.staffedNow(bz) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.counterWait()}
	}
	price := b.priceFor(actorID, bz, item.wareName(), townDay(b.now))
	if b.freeMeal(actorID, actor, bz, item, price, townDay(b.now)) {
		if failure := b.canCarryThing(actorID, itemID, item, true); failure != nil {
			return spatialEffect{}, failure
		}
		item.ForSale, item.Placement = "", Placement{HolderID: actorID}
		message := b.fillPhrase("shop-on-the-town", "The {item} is on the town: you haven't the money, and nobody here goes hungry.", map[string]string{"item": item.Name})
		return spatialEffect{kind: "item_bought", payload: EventPayload{Target: itemID, HolderID: actorID, Shop: bz.FloorID},
			message: message, entityID: itemID, entity: item}, nil
	}
	if actor.Money < price {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-too-dear", "The {item} is {price}, and you have only {money}.",
			map[string]string{"item": item.Name, "price": b.amount(price), "money": b.amount(actor.Money)})}
	}
	if failure := b.canCarryThing(actorID, itemID, item, true); failure != nil {
		return spatialEffect{}, failure
	}
	item.ForSale, item.Placement = "", Placement{HolderID: actorID}
	item = b.cutFlower(item, itemID, b.now)
	message := b.fillPhrase("shop-bought", "You buy the {item} for {price}.", map[string]string{"item": item.Name, "price": b.amount(price)})
	return spatialEffect{kind: "item_bought", payload: EventPayload{Target: itemID, HolderID: actorID, Delta: price, Shop: bz.FloorID},
		message: message, entityID: itemID, entity: item}, nil
}

// freeMealKinds are the shops that give a meal to someone who can't pay.
var freeMealKinds = []string{"cafe", "tea-room", "greengrocer", "butcher", "fishmonger"}

// freeMeal reports whether this food comes free: nobody goes hungry in the
// base game (docs/plans/money.md, step 4). Someone who can't afford a meal
// at a shop that sells meals is given one, once a day, on the town.
func (b *Town) freeMeal(id string, e SpatialEntity, bz *Business, item SpatialEntity, price, day int64) bool {
	return item.Food && e.Money < price && slices.Contains(freeMealKinds, bz.Kind) && b.FedDay[id] != day+1
}

// feed gives a hungry townsperson who can't pay a meal on the town, eaten
// there and then. It reports whether they were fed.
func (b *Town) feed(id string, e *SpatialEntity, bz *Business, stock map[string][]string, names []string, tick int64) bool {
	for _, name := range names {
		if len(stock[name]) == 0 {
			continue
		}
		item := b.Entities[stock[name][0]]
		if !b.freeMeal(id, *e, bz, item, b.priceOf(bz, name, townDay(tick)), townDay(tick)) {
			continue
		}
		eaten := stock[name][0]
		stock[name] = stock[name][1:]
		item.ForSale = ""
		b.Entities[eaten] = item
		b.makeGone(eaten)
		e.AteBy, e.Hungry, e.DaysUnfed = tick+1, false, 0
		b.toiletAfterMeal(id, e, item.Drink, tick) // toilet.go
		b.Entities[id] = *e
		if b.FedDay == nil {
			b.FedDay = map[string]int64{}
		}
		b.FedDay[id] = townDay(tick) + 1
		return true
	}
	return false
}

// settleSale moves the money for something bought, once the purchase is done.
func (b *Town) settleSale(event Event) {
	bz := b.businessOn(event.Payload.Shop)
	buyer := b.Entities[event.ActorID]
	if bz != nil && event.Payload.Delta == 0 { // A free meal (freeMeal).
		if b.FedDay == nil {
			b.FedDay = map[string]int64{}
		}
		b.FedDay[event.ActorID] = townDay(event.Tick) + 1
		return
	}
	if bz == nil || buyer.Money < event.Payload.Delta {
		return
	}
	buyer.Money -= event.Payload.Delta
	b.rememberSale(bz, event.ActorID, b.Entities[event.Payload.Target].wareName(), event.Tick)
	defer b.gotMusic(event.ActorID, b.Entities[event.Payload.Target].wareName()) // music_shop.go
	b.takeSale(bz, event.Payload.Delta)                                          // taxes.go
	b.Entities[event.ActorID] = buyer
	b.keepPokerPurse(event.ActorID, -event.Payload.Delta)
	if event.ActorID != b.playerID() {
		b.boughtFor(event.ActorID, event.Payload.Target, bz, townDay(event.Tick)) // shop_needs.go
	}
}

// forSaleWords is what look says in a shop: what's for sale, and for how much.
func (b *Town) forSaleWords(at CellPosition, tick int64) string {
	bz := b.businessAt(at)
	if bz == nil || !b.hasMoney() || !b.shopOpen(bz, tick) {
		return ""
	}
	stock, day := b.stockOf(bz), townDay(tick)
	var parts []string
	for _, w := range b.waresOf(bz) {
		if len(stock[w.Name]) > 0 {
			parts = append(parts, indefinite(w.Name)+" "+w.Name+", "+b.amount(b.priceOf(bz, w.Name, day)))
		}
	}
	if bz.Kind == villageHallKind { // And whatever else was handed in (hall_jumble.go).
		for _, name := range slices.Sorted(maps.Keys(stock)) {
			if _, listed := b.wareNamed(bz, name); !listed {
				parts = append(parts, indefinite(name)+" "+name+", "+b.amount(b.priceOf(bz, name, day)))
			}
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return b.fillPhrase("shop-for-sale", "For sale here: {wares}.", map[string]string{"wares": strings.Join(parts, "; ")})
}

// isForSaleLine reports whether a scene line is forSaleWords's.
func (b *Town) isForSaleLine(line string) bool {
	if !b.hasMoney() || line == "" {
		return false
	}
	head, tail, _ := strings.Cut(b.phrase("shop-for-sale", "For sale here: {wares}."), "{wares}")
	return strings.HasPrefix(line, head) && strings.HasSuffix(line, tail)
}

func (b *Town) validShops() error {
	for id, day := range b.FedDay {
		if b.Entities[id].Kind != Actor || day < 1 || !b.hasMoney() {
			return fmt.Errorf("invalid free meal for %q", id)
		}
	}
	for id, e := range b.Entities {
		if e.ForSale == "" {
			continue
		}
		bz := b.businessOn(e.ForSale)
		if !b.hasMoney() || bz == nil || e.Kind != Item || e.Gone || e.Placement.HolderID != "" || e.Placement.Cell.FloorID != bz.FloorID ||
			!slices.ContainsFunc(b.waresOf(bz), func(w catalog.Ware) bool { return w.Name == e.wareName() }) {
			return fmt.Errorf("invalid ware %q", id)
		}
	}
	return nil
}
