// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// A stall at the market hall (market.go; the owner's answers, 27 December
// 2026). Anyone grown can rent one for the day, the player and townsfolk
// alike, while there's one left: a few on an ordinary day, more on market day.
//
//   - Selling. Anything of theirs that they're carrying can go on it, cheap, at
//     a fair price or dear. A fair price is what it would cost in a shop. Each
//     person passing looks once a day at one thing, by a check: likelier the
//     cheaper it is and the more charming whoever's selling, and likelier still
//     from someone they like. They buy if they can spare it. The money's the
//     seller's, taxed like a wage.
//   - Leaving it. The market keeper minds a stall while its holder's away, and
//     sells less.
//   - Afterwards. What nobody bought is kept there for whoever put it out, who
//     can take it back any time the hall's open, or rent a stall another day.
//   - Townsfolk who grow things bring some on market day, on a day off, and
//     stay by their stall until it's sold or the morning's gone.

const (
	ActionStall    ActionKind = "rent_a_stall"
	ActionStallPut ActionKind = "sell_on_stall"

	stallRented = "stall_rented"
	stallPut    = "stall_filled"
	stallBought = "stall_bought"

	stallCheap = "cheap"
	stallDear  = "dear"

	stallCheapShare = 70  // In a hundred of a fair price.
	stallDearShare  = 140 // The same.
	stallCheapAt    = 9   // To beat, for somebody to buy it.
	stallFairAt     = 12
	stallDearAt     = 15
	stallMinded     = 3 // Harder to sell with only the keeper minding it.
	stallHolds      = 8 // Things on one stall at most.
	stallPlain      = 2 // What's fair for something no shop sells.
)

// Seeded: each draws its own (seeded_number.go).
var (
	stallsFree    = seededNumber{"market stalls free", 2, 3}
	stallsFreeDay = seededNumber{"market stalls free on the day", 6, 10}
	stallRent     = seededNumber{"market stall rent", 1, 2}
	stallLooks    = seededNumber{"market stall looks", 6, 14}       // Out of a hundred, each minute, somebody there gets round to the stalls.
	stallSeller   = seededNumber{"market stall seller", 11, 14}     // To beat, for a grower to bring some on market day.
	stallSetsOff  = seededNumber{"market stall sets off", 480, 600} // Minutes into the day.
	stallStays    = seededNumber{"market stall stays", 120, 200}    // Minutes.
)

// MarketStall is somebody's stall: the town day it's theirs, and how it's going.
type MarketStall struct {
	Day   int64
	Sold  int    `json:",omitempty"`
	Took  int64  `json:",omitempty"`
	Buyer string `json:",omitempty"` // Who bought last, and what.
	Thing string `json:",omitempty"`
}

var stallIDs = []string{
	"words-stall_rented", "words-stall_put", "words-stall_sold",
	"stall-mine", "stall-mine-empty", "stall-mine-took", "stall-sold-several", "stall-kept", "stall-free", "stall-of",
	"fail-stall", "fail-stall-had", "fail-stall-none", "fail-stall-dear", "fail-stall-nobody",
	"fail-stall-first", "fail-stall-yours", "fail-stall-full", "fail-stall-own", "fail-stall-take",
}

func (b *Town) market() *Business {
	i := slices.IndexFunc(b.Businesses, func(z Business) bool { return z.Kind == marketKind })
	if i < 0 {
		return nil
	}
	return &b.Businesses[i]
}

// hasStall reports whether somebody has a stall on the day of this tick.
func (b *Town) hasStall(id string, tick int64) bool {
	s, ok := b.Stalls[id]
	return ok && s.Day == townDay(tick)
}

// stallsLeft is how many nobody has taken today.
func (b *Town) stallsLeft(tick int64) int {
	n := stallsFree
	if b.marketDay(townDay(tick)) {
		n = stallsFreeDay
	}
	left := b.number(n)
	for _, s := range b.Stalls {
		if s.Day == townDay(tick) {
			left--
		}
	}
	return max(0, left)
}

func (b *Town) stallCost() int64 { return b.coins(int64(b.number(stallRent))) }

// onStall is what somebody has out at the hall, sold today or kept, in order.
func (b *Town) onStall(owner string) []string {
	var ids []string
	for id, e := range b.Entities {
		if e.OnStall == owner && owner != "" && !e.Gone {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// stallGoods is everything for sale on people's stalls now, in order.
func (b *Town) stallGoods(tick int64) []string {
	var ids []string
	for id, e := range b.Entities {
		if e.OnStall != "" && !e.Gone && b.hasStall(e.OnStall, tick) {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// fairPrice is what a shop would ask for something, or a plain sum.
func (b *Town) fairPrice(name string) int64 {
	if bz := b.market(); bz != nil {
		for _, w := range b.marketWares(bz) {
			if w.Name == name {
				return b.coins(stallPlain)
			}
		}
	}
	for _, w := range b.CatalogWares {
		if w.Name == name {
			return max(1, b.coinsBetween("market/fair/"+name, 0, w.Least, w.Most))
		}
	}
	return b.coins(stallPlain)
}

func (b *Town) stallPrice(name, how string) int64 {
	share := int64(100)
	switch how {
	case stallCheap:
		share = stallCheapShare
	case stallDear:
		share = stallDearShare
	}
	return max(1, (b.fairPrice(name)*share+50)/100)
}

// canRentStall reports whether somebody could take a stall now.
func (b *Town) canRentStall(id string) bool {
	bz := b.market()
	return bz != nil && b.hasMoney() && b.atMarket(id, b.now) && b.staffedNow(bz) && !b.employedAt(bz, id) && !b.isChild(id) &&
		!b.hasStall(id, b.now) && b.stallsLeft(b.now) > 0 && b.Entities[id].Money >= b.stallCost()
}

// canStall reports whether somebody could put something out on their stall.
func (b *Town) canStall(id, item string) bool {
	thing := b.Entities[item]
	return b.hasStall(id, b.now) && b.atMarket(id, b.now) && thing.Kind == Item && thing.Portable && !thing.Gone && thing.Condition < conditionBroken && thing.Hot == "" &&
		thing.Placement.HolderID == id && len(b.onStall(id)) < stallHolds
}

// planStall is taking a stall for the day.
func (b *Town) planStall(id string, actor SpatialEntity) (spatialEffect, *actionFailure) {
	bz := b.market()
	vars := map[string]string{"price": b.amount(b.stallCost()), "money": b.amount(actor.Money)}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	switch {
	case bz == nil || !b.hasMoney() || !b.atMarket(id, b.now) || b.employedAt(bz, id) || b.isChild(id):
		return no("fail-stall", "You can rent a stall at the market hall, while it's open.")
	case b.hasStall(id, b.now):
		return no("fail-stall-had", "You've a stall for today already.")
	case b.stallsLeft(b.now) == 0:
		return no("fail-stall-none", "Every stall's taken today.")
	case !b.staffedNow(bz):
		return no("fail-stall-nobody", "There's nobody here to rent one from.")
	case actor.Money < b.stallCost():
		return no("fail-stall-dear", "A stall is {price} for the day, and you have only {money}.")
	}
	message := fillVars(b.pickWord("stall_rented", fmt.Sprintf("%s/%d", id, townDay(b.now))), vars)
	return spatialEffect{kind: stallRented, payload: EventPayload{Shop: bz.FloorID, Delta: b.stallCost()}, message: message, entityID: id, entity: actor}, nil
}

// planStallPut is putting something of your own out, at a price.
func (b *Town) planStallPut(id, itemID, how string) (spatialEffect, *actionFailure) {
	item, bz := b.Entities[itemID], b.market()
	vars := map[string]string{"item": item.Name}
	no := func(line, fallback string) (spatialEffect, *actionFailure) {
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase(line, fallback, vars)}
	}
	switch {
	case how != "" && how != stallCheap && how != stallDear:
		return spatialEffect{}, b.invalidRequest("fail-stall", "You can rent a stall at the market hall, while it's open.")
	case bz == nil || !b.atMarket(id, b.now) || !b.hasStall(id, b.now):
		return no("fail-stall-first", "Rent a stall at the market hall first.")
	case item.Kind != Item || item.Placement.HolderID != id || item.Gone || !item.Portable || item.Hot != "":
		return no("fail-stall-yours", "That isn't yours to sell.")
	case item.Condition == conditionBroken:
		return no("fail-stall-broken", "Nobody will buy the {item} broken. Have it mended first.") // condition.go
	case !b.canStall(id, itemID):
		return no("fail-stall-full", "There's no room left on your stall.")
	}
	item.OnStall, item.Asking, item.Placement = id, b.wornPrice(b.stallPrice(item.wareName(), how), item), Placement{Cell: b.counterOf(bz)}
	vars["price"] = b.amount(item.Asking)
	return spatialEffect{kind: stallPut, payload: EventPayload{Target: itemID, Destination: item.Placement.Cell, Shop: bz.FloorID, Body: how},
		message: fillVars(b.pickWord("stall_put", id+"/"+itemID), vars), entityID: itemID, entity: item}, nil
}

// planStallBuy is buying from somebody's stall.
func (b *Town) planStallBuy(id string, actor SpatialEntity, itemID string) (spatialEffect, *actionFailure) {
	item, bz := b.Entities[itemID], b.market()
	switch {
	case item.OnStall == id:
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-stall-own", "That's yours already. Take it back if you want it.")
	case bz == nil || item.Gone || !b.atMarket(id, b.now) || !b.hasStall(item.OnStall, b.now):
		return spatialEffect{}, b.actionFail("target_unavailable", "fail-not-for-sale", "That isn't for sale here.")
	case !b.atMarket(item.OnStall, b.now) && !b.staffedNow(bz):
		return spatialEffect{}, b.actionFail("action_unavailable", "fail-nobody-to-pay", "There's nobody here to pay.")
	case actor.Money < item.Asking:
		return spatialEffect{}, &actionFailure{"action_unavailable", b.fillPhrase("fail-too-dear", "The {item} is {price}, and you have only {money}.",
			map[string]string{"item": item.Name, "price": b.amount(item.Asking), "money": b.amount(actor.Money)})}
	}
	if failure := b.canCarryThing(id, itemID, item, true); failure != nil {
		return spatialEffect{}, failure
	}
	seller, price := item.OnStall, item.Asking
	item.OnStall, item.Asking, item.Placement = "", 0, Placement{HolderID: id}
	return spatialEffect{kind: stallBought, payload: EventPayload{Target: itemID, HolderID: id, Delta: price, Shop: bz.FloorID, Body: seller}, entityID: itemID, entity: item,
		message: b.fillPhrase("shop-bought", "You buy the {item} for {price}.", map[string]string{"item": item.Name, "price": b.amount(price)})}, nil
}

// stallEvent moves the money for a stall's rent or a sale (notebook.go).
func (b *Town) stallEvent(event Event) {
	id, price := event.ActorID, event.Payload.Delta
	switch event.Kind {
	case stallRented:
		bz, e := b.businessOn(event.Payload.Shop), b.Entities[id]
		if bz == nil || e.Money < price {
			return
		}
		e.Money -= price
		b.Entities[id] = e
		b.takeSale(bz, price) // taxes.go
		b.keepPokerPurse(id, -price)
		b.keepStall(id, MarketStall{Day: townDay(event.Tick)})
	case stallBought:
		b.stallPaid(id, event.Payload.Body, b.Entities[event.Payload.Target].Name, price)
	}
}

func (b *Town) keepStall(id string, s MarketStall) {
	b.Stalls = maps.Clone(b.Stalls)
	if b.Stalls == nil {
		b.Stalls = map[string]MarketStall{}
	}
	b.Stalls[id] = s
}

// stallPaid moves the money for something sold, less the tax, and counts it.
func (b *Town) stallPaid(buyer, seller, thing string, price int64) {
	e := b.Entities[buyer]
	e.Money -= price
	b.Entities[buyer] = e
	b.keepPokerPurse(buyer, -price)
	take := price
	if budget := b.budget(); budget != nil {
		tax := b.taxOn(price)
		*budget += tax
		take -= tax
	}
	s := b.Entities[seller]
	s.Money += take
	b.Entities[seller] = s
	b.keepPokerPurse(seller, take)
	stall := b.Stalls[seller]
	stall.Sold, stall.Took, stall.Buyer, stall.Thing = stall.Sold+1, stall.Took+take, buyer, thing
	b.keepStall(seller, stall)
}

// stallRounds lets townsfolk at the market look over people's stalls, each
// once a day (shops.go, every minute).
func (b *Town) stallRounds(tick int64) {
	bz := b.market()
	if bz == nil || len(b.Stalls) == 0 {
		return
	}
	day := townDay(tick)
	if bz.Shut { // Closed for good: people get their things back on the step.
		for owner := range b.Stalls {
			for _, id := range b.onStall(owner) {
				e := b.Entities[id]
				e.OnStall, e.Asking, e.Placement = "", 0, Placement{Cell: bz.Outside}
				b.Entities[id] = e
			}
		}
		b.Stalls = nil
		return
	}
	if !b.shopOpen(bz, tick) {
		return
	}
	goods := b.stallGoods(tick)
	if len(goods) == 0 {
		return
	}
	for _, id := range b.peopleOn(bz.FloorID) {
		e := b.Entities[id]
		if id == b.playerID() || b.isChild(id) || b.employedAt(bz, id) || !e.aware() || e.Dead || e.StallDay == day || len(goods) == 0 ||
			!b.chance("market/stall/looks/"+id, uint64(tick), 100, int64(b.number(stallLooks))) {
			continue
		}
		i := int(seededSample(b.Seed, "market/stall/eyes/"+id, uint64(day)) % uint64(len(goods)))
		item := b.Entities[goods[i]]
		if item.OnStall == id {
			continue // Their own.
		}
		e.StallDay = day
		b.Entities[id] = e
		if e.Money-item.Asking < b.moneyKeptBack(id) || !b.wantsFromStall(id, item, tick) {
			continue
		}
		seller, name, price := item.OnStall, item.Name, item.Asking
		item.OnStall, item.Asking = "", 0
		b.Entities[goods[i]] = item
		b.makeGone(goods[i]) // Taken home, and out of the story.
		b.stallPaid(id, seller, name, price)
		goods = slices.Delete(goods, i, i+1)
	}
}

// wantsFromStall is one person's check over one thing.
func (b *Town) wantsFromStall(id string, item SpatialEntity, tick int64) bool {
	target, fair := stallFairAt, b.fairPrice(item.wareName())
	if item.Asking < fair {
		target = stallCheapAt
	} else if item.Asking > fair {
		target = stallDearAt
	}
	charm, liked := 0, 0
	if b.atMarket(item.OnStall, tick) {
		charm = modifier(b.charmNow(b.Entities[item.OnStall]))
	} else {
		target += stallMinded
	}
	if b.likes(id, item.OnStall) {
		liked = 2
	}
	return b.check("market/stall/buys/"+id, uint64(townDay(tick)), target, charm, liked)
}

// stallLines is what somebody at the market sees of people's stalls.
func (b *Town) stallLines(id string, tick int64) []string {
	bz := b.market()
	if bz == nil || !b.atMarket(id, tick) || !b.hasMoney() {
		return nil
	}
	list := func(ids []string) string {
		var parts []string
		for _, item := range ids {
			e := b.Entities[item]
			parts = append(parts, indefinite(e.Name)+" "+e.Name+", "+b.amount(e.Asking))
		}
		return strings.Join(parts, "; ")
	}
	var lines []string
	mine := b.onStall(id)
	switch {
	case b.hasStall(id, tick):
		if len(mine) > 0 {
			lines = append(lines, b.fillPhrase("stall-mine", "On your stall: {wares}.", map[string]string{"wares": list(mine)}))
		} else {
			lines = append(lines, b.phrase("stall-mine-empty", "Your stall's bare."))
		}
		if s := b.Stalls[id]; s.Sold > 0 {
			lines[0] += " " + b.fillPhrase("stall-mine-took", "Sold today: {n}, for {price} after tax.", map[string]string{"n": numberWord(s.Sold), "price": b.amount(s.Took)})
		}
	case len(mine) > 0:
		lines = append(lines, b.fillPhrase("stall-kept", "Kept behind the counter for you: {things}.", map[string]string{"things": b.namesOf(mine)}))
	}
	by := map[string][]string{}
	for _, item := range b.stallGoods(tick) {
		if owner := b.Entities[item].OnStall; owner != id {
			by[owner] = append(by[owner], item)
		}
	}
	for _, owner := range slices.Sorted(maps.Keys(by)) {
		lines = append(lines, b.fillPhrase("stall-of", "On {name}'s stall: {wares}.", map[string]string{"name": b.theName(owner), "wares": list(by[owner])}))
	}
	if b.canRentStall(id) {
		lines = append(lines, b.fillPhrase("stall-free", "There's a stall going, {price} for the day.", map[string]string{"price": b.amount(b.stallCost())}))
	}
	return lines
}

func (b *Town) namesOf(ids []string) string {
	var names []string
	for _, id := range ids {
		names = append(names, indefinite(b.Entities[id].Name)+" "+b.Entities[id].Name)
	}
	return strings.Join(names, ", ")
}

// stallSold tells whoever's by their stall what's just gone (coordinator.go).
func (b *Town) stallSold(before *Town, id string) string {
	was, is := before.Stalls[id], b.Stalls[id]
	if was.Day != is.Day || is.Sold <= was.Sold || !b.atMarket(id, b.now) {
		return ""
	}
	if n := is.Sold - was.Sold; n > 1 {
		return b.fillPhrase("stall-sold-several", "{n} things go from your stall, for {price}.", map[string]string{"n": capitalize(numberWord(n)), "price": b.amount(is.Took - was.Took)})
	}
	return fillVars(b.pickWord("stall_sold", fmt.Sprintf("%s/%d/%d", id, is.Day, is.Sold)), map[string]string{
		"Name": capitalize(b.theName(is.Buyer)), "name": b.theName(is.Buyer), "thing": is.Thing, "price": b.amount(is.Took - was.Took)})
}

// stallTurn takes a townsperson who grows things to market with some of them,
// on a day off that's market day, and keeps them by their stall.
func (b *Town) stallTurn(id string, e SpatialEntity, tick int64, act func(Proposal) spatialEffect) (spatialEffect, bool) {
	day, bz := townDay(tick), b.market()
	if e.StallUntil == 0 {
		if bz == nil || !b.hasMoney() || !b.marketDay(day) || b.ClockMinute(tick) != int64(b.numberOf(fmt.Sprintf("%s/%d", id, day), stallSetsOff)) || b.isChild(id) || !b.shopOpen(bz, tick) || b.worksShifts(id) && !b.offWork(id, day) ||
			b.homeAt(e.Placement.Cell) != b.homeOf(id) || b.onShift(id) || b.residentBusy(id, tick) || b.gameOf(id) != "" ||
			b.grieving(id) || b.exhausted(e) || e.needsToilet(tick) || b.stallsLeft(tick) == 0 || e.Money < b.stallCost() {
			return spatialEffect{}, false
		}
		if len(b.showable(id)) == 0 {
			larder := b.fromLarder(id)
			if larder == "" || b.canCarryThing(id, larder, b.Entities[larder], true) != nil {
				return spatialEffect{}, false
			}
			item := b.Entities[larder]
			item.Placement = Placement{HolderID: id}
			b.Entities[larder] = item
		}
		if !b.check("market/stall/brings/"+id, uint64(day), b.numberOf(id, stallSeller), modifier(e.Outgoing), modifier(e.Careful)) {
			return spatialEffect{}, false
		}
		for item := b.fromLarder(id); item != "" && b.canCarryThing(id, item, b.Entities[item], true) == nil; item = b.fromLarder(id) {
			thing := b.Entities[item] // As much as they can carry.
			thing.Placement = Placement{HolderID: id}
			b.Entities[item] = thing
		}
		e = b.Entities[id]
		e.StallUntil = tick + b.minutesOf(id, stallStays)
		b.Entities[id] = e
	}
	there := bz != nil && e.Placement.Cell.FloorID == bz.FloorID
	soldOut := there && b.hasStall(id, tick) && len(b.onStall(id)) == 0 && len(b.showable(id)) == 0
	if bz == nil || soldOut || tick >= e.StallUntil || !b.shopOpen(bz, tick) || b.exhausted(e) || e.needsToilet(tick) {
		for _, item := range b.onStall(id) { // The rest goes home with them, and is eaten there.
			thing := b.Entities[item]
			thing.OnStall, thing.Asking = "", 0
			b.Entities[item] = thing
			b.makeGone(item)
		}
		e.StallUntil = 0
		b.Entities[id] = e
		if !there {
			return spatialEffect{}, false
		}
		return act(Proposal{Action: ActionGoOut}), true
	}
	if b.residentBusy(id, tick) {
		return spatialEffect{}, true
	}
	if !there {
		return act(Proposal{Action: ActionGoInto, Args: ActionArgs{Target: bz.FloorID}}), true
	}
	if b.canRentStall(id) {
		return act(Proposal{Action: ActionStall}), true
	}
	mine := b.showable(id)
	for _, name := range slices.Sorted(maps.Keys(mine)) {
		if b.canStall(id, mine[name]) {
			how := []string{"", stallCheap, "", stallDear}[seededSample(b.Seed, "market/stall/asks/"+id, 0)%4]
			return act(Proposal{Action: ActionStallPut, Args: ActionArgs{Target: mine[name], Body: how}}), true
		}
	}
	return spatialEffect{}, true // Minding it.
}

func (b *Town) validStalls() error {
	for id, s := range b.Stalls {
		if b.Entities[id].Kind != Actor || s.Day < 1 || s.Sold < 0 || s.Took < 0 || !b.hasMoney() || b.market() == nil {
			return fmt.Errorf("invalid stall of %q", id)
		}
	}
	for id, e := range b.Entities {
		if e.StallDay < 0 || e.StallUntil < 0 || (e.StallDay > 0 || e.StallUntil > 0) && e.Kind != Actor {
			return fmt.Errorf("invalid market day for %q", id)
		}
		if e.OnStall == "" && e.Asking == 0 {
			continue
		}
		if _, ok := b.Stalls[e.OnStall]; !ok || e.Kind != Item || e.Asking < 1 || e.Gone || e.ForSale != "" || e.Placement.HolderID != "" || e.Placement.Cell.FloorID != b.market().FloorID {
			return fmt.Errorf("invalid thing on a stall %q", id)
		}
	}
	return nil
}
