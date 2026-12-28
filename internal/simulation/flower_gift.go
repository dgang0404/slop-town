// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var flowerGiftIDs = []string{"flower-busy", "flower-love", "flower-yes", "flower-plain", "flower-no", "flower-row", "flower-received"}

func (b *Town) plantFree(id string) bool {
	e := b.Entities[id]
	if !e.aware() || e.Dead || e.WalkWith != nil || e.HeldUntil > 0 || e.OutTogether != nil && e.OutTogether.Until > b.now || b.residentBusy(id, b.now) || b.gameOf(id) != "" || b.grieving(id) {
		return false
	}
	_, _, _, working := b.shiftHere(id, b.now)
	return !working
}

func (b *Town) flowerTaste(id, crop string) int {
	kinds := b.flowers()
	if len(kinds) == 0 {
		return 0
	}
	favourite := b.rangeFor("flower/favourite/"+id, 0, len(kinds)-1)
	if kinds[favourite] == crop {
		return b.rangeFor("flower/joy/"+id, 2, 5)
	}
	dislike := b.rangeFor("flower/dislike/"+id, 0, len(kinds))
	if dislike < len(kinds) && kinds[dislike] == crop {
		return -b.rangeFor("flower/displeasure/"+id, 2, 6)
	}
	return 0
}

func (b *Town) flowerOffer(a, z, key, crop string) (spatialEffect, *actionFailure) {
	item := b.Entities[key]
	day := townDay(b.now)
	if !b.plantFree(a) || !b.plantFree(z) || b.Entities[z].Bonds[a].FlowerDay == day {
		return spatialEffect{}, b.actionUnavailable("flower-busy", "This is a bad moment for flowers.")
	}
	e := b.Entities[z]
	taste := b.flowerTaste(z, crop)
	fit := taste
	occasion := b.flowerOccasion(a, z, item)
	if occasion != "" {
		fit += b.rangeFor("flower/occasion/"+z, 2, 5)
	}
	if _, season := b.cropData(crop, b.now); season {
		fit += b.rangeFor("flower/fresh/"+z, 1, 3)
	}
	if b.likes(z, a) {
		fit += modifier(e.Warm)
	}
	choice := "plain"
	kind := "item_given"
	if !b.check("flower/receive/"+a+"/"+z, uint64(day), b.rangeFor("flower/welcome/"+z, 6, 11), fit, modifier(e.Warm), -e.Irritated, b.BodyModifier(z, b.now)) {
		choice = "no"
		kind = "flowers_declined"
		if taste < 0 && !b.check("flower/tact/"+z, uint64(day), b.rangeFor("flower/patience/"+z, 8, 15), modifier(e.Warm), -e.Irritated) {
			choice = "row"
		}
	} else {
		if fail := b.canCarry(z, item, false); fail != nil {
			return spatialEffect{}, fail
		}
		item.Placement = Placement{HolderID: z}
		if taste > 0 {
			choice = "love"
		} else if fit > 0 {
			choice = "yes"
		}
	}
	words := b.fillPhrase("flower-"+choice, "{who} considers the {item}.", map[string]string{"who": capitalize(b.theName(z)), "item": item.Name})
	if kind == "item_given" && occasion != "" {
		words += " " + b.phrase("flower-"+occasion, "“Thank you.”")
	}
	return spatialEffect{entityID: key, entity: item, kind: kind, payload: EventPayload{HolderID: z, Target: key, Body: "flower/" + choice}, message: words}, nil
}

func (b *Town) receivedFlowers(event Event) {
	p := event.Payload
	choice, ok := strings.CutPrefix(p.Body, "flower/")
	if !ok {
		return
	}
	a, z := event.ActorID, p.HolderID
	day := townDay(event.Tick)
	b.changeBond(z, a, func(r *Bond) { r.FlowerDay = day })
	switch choice {
	case "love", "yes":
		b.warmTo(z, a)
		steps := 1
		if choice == "love" {
			steps = b.rangeFor("flower/pleased/"+z, 1, 2)
			b.warmTo(z, a)
		}
		b.react(reaction{who: z, about: a, feeling: feelPleased, steps: steps})
	case "row":
		b.react(reaction{who: z, about: a, feeling: feelIrritated, steps: b.rangeFor("flower/snub/"+z, 1, 2)})
		for _, pair := range [][2]string{{a, z}, {z, a}} {
			b.changeBond(pair[0], pair[1], func(r *Bond) { r.AtOdds = true; r.Last = day; r.LastTalk = event.Tick })
			b.coolTo(pair[0], pair[1])
		}
		if b.Entities[z].Bonds[a].LastDate > 0 && !b.likes(z, a) {
			b.stopDating(z, a)
			b.declined(z, a, day)
		}
	}
}

func (b *Town) heldFlower(id string) string {
	first := ""
	for key, item := range b.Entities {
		if item.Placement.HolderID == id && item.Kind == Item && !item.Gone && (first == "" || key < first) && b.flowerKind(item.Name) != "" {
			first = key
		}
	}
	return first
}

func (b *Town) giveFlowers(id string, e SpatialEntity, tick int64) (spatialEffect, bool) {
	if b.Phrases["flower-crops"] == "" || seededSample(b.Seed, "flower/offer/"+id, uint64(tick))%uint64(b.numberOf(id, seededNumber{"flower thought", 12, 35})) != 0 || !b.plantFree(id) {
		return spatialEffect{}, false
	}
	if seller := b.plantSeller(id, "florist"); seller != "" && b.Entities[id].AskedFlower != townDay(tick) && b.check("flower/question/"+id, uint64(townDay(tick)), b.rangeFor("flower/interest/"+id, 8, 15), modifier(e.Curious)) {
		kinds := b.flowers()
		if len(kinds) > 0 {
			if answer, fail := b.askFlower(id, kinds[b.rangeFor("flower/ask/"+id, 0, len(kinds)-1)]); fail == nil {
				return answer, true
			}
		}
	}
	item := b.heldFlower(id)
	if item == "" {
		return spatialEffect{}, false
	}
	if effect, ok := b.preserveFlowers(id, item); ok {
		return effect, true
	}
	for _, z := range b.sortedActors() {
		other := b.Entities[z]
		if z == id || !inReach(e.Placement.Cell, other.Placement.Cell) || !b.knowsForTalk(id, z) || !b.plantFree(z) || e.Bonds[z].FlowerDay == townDay(tick) {
			continue
		}
		if !b.check("flower/give/"+id+"/"+z, uint64(townDay(tick)), b.rangeFor("flower/generosity/"+id, 9, 15), modifier(e.Warm), e.Affection[z], b.BodyModifier(id, tick)) {
			continue
		}
		if f := b.Entities[item]; f.Arrangement == "" {
			move := ""
			if e.Bonds[z].AtOdds {
				move = "sorry"
			} else if b.flowerDay("town") || b.likes(id, z) && b.flowerDay(z) {
				move = "posy"
			}
			if move != "" {
				if effect, fail := b.arrangeFlowers(id, move+" "+f.Name); fail == nil {
					return effect, true
				}
			}
		}
		if effect, fail := b.give(id, e, item, z); fail == nil {
			return effect, true
		}
	}
	return spatialEffect{}, false
}

// A shopper can have somebody in mind without knowing their taste.
// They pick a flower they like themselves, within their spending money.
func (b *Town) flowerShopping(id string, tick int64) bool {
	day := townDay(tick)
	e := b.Entities[id]
	if b.Phrases["flower-crops"] == "" || !b.hasMoney() || !b.check("flower/shopping/"+id, uint64(day), b.rangeFor("flower/errand/"+id, 11, 17), modifier(e.Warm), b.BodyModifier(id, tick)) {
		return false
	}
	for other, bond := range e.Bonds {
		if other != id && (bond.AtOdds || b.likes(id, other)) && !b.Entities[other].Dead && b.knowsForTalk(id, other) {
			return b.plantFree(id) && b.heldFlower(id) == ""
		}
	}
	return false
}

func (b *Town) pickFlower(id string, bz *Business, stock map[string][]string, day int64) string {
	best := ""
	for _, crop := range b.flowers() {
		_, name, ok := strings.Cut(b.phraseBody("garden-"+crop, ""), "|")
		if !ok || len(stock[name]) == 0 || b.Entities[id].Money-b.priceFor(id, bz, name, day) < b.moneyKeptBack(id) || b.canCarryThing(id, stock[name][0], b.Entities[stock[name][0]], false) != nil {
			continue
		}
		if taste := b.flowerTaste(id, crop); taste > 0 {
			return name
		} else if taste == 0 && (best == "" || seededSample(b.Seed, "flower/buy/"+id+"/"+name, uint64(day)) > seededSample(b.Seed, "flower/buy/"+id+"/"+best, uint64(day))) {
			best = name
		}
	}
	return best
}

func (b *Town) flowerErrand(id string, tick int64) string {
	day := townDay(tick)
	if b.ShoppedDay[id] == day+1 || !b.flowerShopping(id, tick) {
		return ""
	}
	for i := range b.Businesses {
		shop := &b.Businesses[i]
		if b.plantTrade(shop) == "florist" && b.shopOpen(shop, tick) && !b.employedAt(shop, id) && !b.barred(id, shop, tick) && b.pickFlower(id, shop, b.stockOf(shop), day) != "" {
			return shop.FloorID
		}
	}
	return ""
}
