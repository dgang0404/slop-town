// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// Shopping by need (owner, 24 December 2026, by the question tool: "what
// they need and want (food, gifts, treats, tools for their hobbies), by
// nature and purse, taken home"). What a townsperson buys in a shop is what
// presses most on them, by what each ware is for (its use, in the catalog):
//   - Food for home, when the larder's empty: bought before anything else,
//     carried home and put in the larder.
//   - Something for a hobby they have and haven't the thing for yet.
//   - A gift for the one they're fondest of, now and then, by how warm they
//     are; carried until they meet, and handed over.
//   - A treat, more often when they're low, or by an outgoing nature.
//   - Something useful, by a careful nature, once in a while.
// Within what they can spare, cheapest first among equals. Prices already
// rise a little when something's short (priceOf). The same for the player,
// who chooses for themselves.

const (
	wareStaple = "staple" // Food for home.
	wareTreat  = "treat"
	wareGift   = "gift"
	wareUseful = "useful"
	wareHobby  = "hobby" // Ware.Hobby names which.
	wareToy    = "toy"   // A grown-up's toy, where a pack allows them (sex_toys.go).
)

var (
	giftEvery   = seededNumber{"gift every", 7, 21}   // Days, at least, between gifts to the same person.
	usefulEvery = seededNumber{"useful every", 5, 12} // Days between a careful shopper buying something useful.
)

var shopNeedIDs = []string{"gift-received"}

// wareUse is what a ware is for: its catalog use, or, for one with none
// (a pack's), a treat if it's food and useful if not.
func wareUse(w catalog.Ware) string {
	switch {
	case w.Use != "":
		return w.Use
	case w.Food:
		return wareTreat
	}
	return wareUseful
}

// wareNamed is the catalog's ware of this name at this shop.
func (b *Town) wareNamed(bz *Business, name string) (catalog.Ware, bool) {
	for _, w := range b.waresOf(bz) {
		if w.Name == name {
			return w, true
		}
	}
	return catalog.Ware{}, false
}

// wareNeed is how much a ware presses on someone today: 0 not at all.
func (b *Town) wareNeed(id string, w catalog.Ware, day int64) int {
	e := b.Entities[id]
	if b.wantsToMake(id, w.Name, day) {
		return makingNeed // crafting_home.go
	}
	switch wareUse(w) {
	case wareStaple:
		if b.homeOf(id) != nil && !b.foodAtHome(id) && !b.carriesFood(id) {
			return 5
		}
	case wareHobby:
		if w.Hobby != "" && b.hasHobby(id, w.Hobby) && !b.carries(id, w.Name) {
			return 4
		}
	case wareToy:
		if b.wantsToys(id) && !b.hasToy(id) {
			return 4
		}
	case wareGift:
		if b.giftFor(id, day) != "" && !b.carriesGift(id) {
			return 3
		}
	case wareTreat:
		switch b.moodState(id) {
		case "sad", "flat", "weary", "lonely", "anxious", "frustrated":
			return 3
		}
		if e.Outgoing >= outgoingLevel {
			return 1
		}
	case wareCrook:
		if e.Crook == crookBurglar && b.lockpickOf(id) == "" {
			return armsNeed // brawl_locks.go
		}
	case wareArms:
		if b.wantsArm(id, w.Name) {
			return armsNeed // brawl_arms.go
		}
	case wareUseful:
		every := int64(b.numberOf(id, usefulEvery))
		if e.Careful >= outgoingLevel && (day+int64(seededSample(b.Seed, "useful/day/"+id, 0)%uint64(every)))%every == 0 {
			return 1
		}
	}
	return 0
}

// neededWare picks, of the names on offer, what presses most: "" if
// nothing does. afford says whether a price is within what they'd spend.
func (b *Town) neededWare(id string, bz *Business, names []string, day int64, afford func(name string, price int64, staple bool) bool) string {
	best, bestNeed, bestPrice := "", 0, int64(0)
	for _, name := range slices.Sorted(slices.Values(names)) {
		w, ok := b.wareNamed(bz, name)
		if !ok {
			continue
		}
		need := b.wareNeed(id, w, day)
		price := b.priceFor(id, bz, name, day)
		if need == 0 || !afford(name, price, wareUse(w) == wareStaple) {
			continue
		}
		if need > bestNeed || need == bestNeed && price < bestPrice {
			best, bestNeed, bestPrice = name, need, price
		}
	}
	return best
}

// boughtFor settles a ware bought by need: food for home and a gift are
// carried; a gift remembers who it's for.
func (b *Town) boughtFor(id, item string, bz *Business, day int64) {
	w, ok := b.wareNamed(bz, b.Entities[item].wareName())
	stuff := ok && len(homeProjects[w.Name]) > 0 // To make a present of (crafting_home.go).
	if !ok || wareUse(w) != wareGift && wareUse(w) != wareStaple && !stuff {
		return
	}
	if wareUse(w) == wareGift || stuff {
		who := b.giftFor(id, day)
		if who == "" {
			return
		}
		it := b.Entities[item]
		it.GiftFor = who
		b.Entities[item] = it
	}
	e := b.Entities[id]
	e.Shopping = true // So the turns below look only at those carrying something.
	b.Entities[id] = e
}

// keptBought reports whether a ware bought in passing is carried rather
// than taken straight home: food for home, a gift, and a hobby's things.
func (b *Town) keptBought(bz *Business, name string) bool {
	w, ok := b.wareNamed(bz, name)
	return ok && (wareUse(w) == wareStaple || wareUse(w) == wareGift || wareUse(w) == wareHobby || wareUse(w) == wareArms || wareUse(w) == wareCrook || wareUse(w) == wareToy)
}

func (b *Town) carries(id, name string) bool {
	for _, e := range b.Entities {
		if e.Placement.HolderID == id && e.Name == name && !e.Gone {
			return true
		}
	}
	return false
}

func (b *Town) carriesFood(id string) bool {
	for _, e := range b.Entities {
		if e.Placement.HolderID == id && e.Food && !e.Gone {
			return true
		}
	}
	return false
}

func (b *Town) carriesGift(id string) bool {
	for _, e := range b.Entities {
		if e.Placement.HolderID == id && e.GiftFor != "" && !e.Gone {
			return true
		}
	}
	return false
}

// giftFor is who someone would buy a gift for today: the one they're
// fondest of (their partner first), not given one lately, by a check of
// how warm they are. "" for nobody.
func (b *Town) giftFor(id string, day int64) string {
	e := b.Entities[id]
	if id == b.playerID() || b.isChild(id) {
		return ""
	}
	if who := b.birthdayToMind(id, tickAt(day, 12*60)); who != "" {
		return who // presents.go
	}
	if !b.check("gift/mind/"+id, uint64(day), b.rangeFor("gift/thought/"+id, 12, 17), modifier(e.Warm)) {
		return ""
	}
	best, fond := "", likedLevel-1
	for _, other := range b.sortedActors() {
		o := b.Entities[other]
		if other == id || o.Dead || !b.knowsForTalk(id, other) {
			continue
		}
		if last := e.Bonds[other].GiftDay; last > 0 && day-last < int64(b.numberOf(id, giftEvery)) {
			continue
		}
		a := e.Affection[other]
		if other == e.Partner {
			a += 10
		}
		if a > fond {
			best, fond = other, a
		}
	}
	return best
}

// stowShopping puts food a townsperson carried home into the larder.
func (b *Town) stowShopping(id string) {
	home := b.homeOf(id)
	if home == nil || id == b.playerID() || !b.Entities[id].Shopping {
		return
	}
	larder := b.larderOn(home.FloorID)
	if larder == "" {
		return
	}
	for _, item := range slices.Sorted(maps.Keys(b.Entities)) {
		it := b.Entities[item]
		if it.Placement.HolderID == id && it.Food && !it.Gone && it.GiftFor == "" {
			it.Placement = Placement{HolderID: larder}
			b.Entities[item] = it
		}
	}
	if !b.carriesGift(id) {
		e := b.Entities[id]
		e.Shopping = false
		b.Entities[id] = e
	}
}

// giftTurn hands a gift to the one it's for, once they're within reach.
func (b *Town) giftTurn(id string, e SpatialEntity, tick int64) (spatialEffect, bool) {
	if !e.Shopping {
		return spatialEffect{}, false
	}
	for _, item := range slices.Sorted(maps.Keys(b.Entities)) {
		it := b.Entities[item]
		if it.Placement.HolderID != id || it.GiftFor == "" || it.Gone || len(homeProjects[it.Name]) > 0 {
			continue // Cloth and the like is still to be made into something (crafting_home.go).
		}
		z := b.Entities[it.GiftFor]
		if z.Dead {
			it.GiftFor = "" // Theirs now.
			b.Entities[item] = it
			continue
		}
		if !z.aware() || !inReach(e.Placement.Cell, z.Placement.Cell) {
			continue
		}
		effect, fail := b.give(id, e, item, it.GiftFor)
		if fail != nil || effect.kind != "item_given" {
			continue
		}
		if effect.payload.Body == "" { // Flowers go their own way (flower_gift.go).
			effect.payload.Body = "gift"
		}
		return effect, true
	}
	return spatialEffect{}, false
}

// receivedGift is a gift taken: the one given it warms to the giver and is
// pleased, and the giver remembers the day (notebook.go).
func (b *Town) receivedGift(event Event) {
	if event.Payload.Body != "gift" {
		return
	}
	a, z := event.ActorID, event.Payload.HolderID
	if it, ok := b.Entities[event.Payload.Target]; ok {
		it.GiftFor = ""
		b.Entities[event.Payload.Target] = it
	}
	day := townDay(event.Tick)
	b.changeBond(a, z, func(r *Bond) { r.GiftDay = day })
	b.birthdayPresent(a, z, event.Tick)        // presents.go
	b.kindnessDone(z, a, kindGift, event.Tick) // To thank them for (kindness.go).
	b.warmTo(z, a)
	b.madePresent(a, z, event) // crafting_home.go
	them := b.Entities[z]
	feel(&them.Pleased, &them.PleasedFade, &them.Embarrassed, &them.EmbarrassedFade, b.pleasedStepFor(z), FeltPleased, FeltMorePleased, FeltEased)
	b.Entities[z] = them
}
