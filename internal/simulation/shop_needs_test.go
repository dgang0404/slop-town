// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// shopSelling is a shop in the town with a ware of this use for sale, and
// the names it sells.
func shopSelling(b *Town, use string) (*Business, []string) {
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) {
			continue
		}
		var names []string
		has := false
		for _, w := range b.waresOf(bz) {
			names = append(names, w.Name)
			has = has || wareUse(w) == use
		}
		if has {
			return bz, names
		}
	}
	return nil, nil
}

// What a townsperson buys is what presses most: food for an empty larder,
// then their hobby's things, a gift for the one they're fondest of, a treat
// when they're low (shop_needs.go).
func TestShoppingByNeed(t *testing.T) {
	var b *Town
	for seed := int64(1); seed < 20 && b == nil; seed++ {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, seed)
		if err != nil {
			t.Fatal(err)
		}
		if bz, _ := shopSelling(c.town, wareStaple); bz != nil {
			b = c.town
		}
	}
	if b == nil {
		t.Fatal("no town has a shop selling food for home")
	}
	var who string
	for _, id := range b.sortedActors() {
		if id != b.playerID() && !b.isChild(id) && b.homeOf(id) != nil && b.larderOn(b.homeOf(id).FloorID) != "" {
			who = id
			break
		}
	}
	if who == "" {
		t.Fatal("nobody with a larder")
	}
	day := int64(3)
	any := func(string, int64, bool) bool { return true }
	// Food for home: an empty larder comes first.
	grocer, names := shopSelling(b, wareStaple)
	if grocer == nil {
		t.Fatal("no shop sells food for home")
	}
	larder := b.larderOn(b.homeOf(who).FloorID)
	for id, f := range b.Entities {
		if f.Placement.HolderID == larder {
			f.Gone = true
			b.Entities[id] = f
		}
	}
	if b.foodAtHome(who) {
		t.Fatal("the larder isn't empty")
	}
	got := b.neededWare(who, grocer, names, day, any)
	if w, _ := b.wareNamed(grocer, got); wareUse(w) != wareStaple {
		t.Fatal("an empty larder, and they bought", got)
	}
	// Carried home, it goes in the larder.
	item := "test/bought-food"
	b.Entities[item] = SpatialEntity{Kind: Item, Portable: true, Food: true, Name: got, Placement: Placement{HolderID: who}}
	withTraits(b, who, func(e *SpatialEntity) { e.Shopping = true })
	b.stowShopping(who)
	if b.Entities[item].Placement.HolderID != larder || !b.foodAtHome(who) {
		t.Fatal("the food wasn't put in the larder")
	}
	if b.Entities[who].Shopping {
		t.Fatal("still marked as carrying shopping")
	}
	// Low, with food at home: a treat.
	if treats, names := shopSelling(b, wareTreat); treats != nil {
		withTraits(b, who, func(e *SpatialEntity) { e.Mood = -maxMood })
		if got := b.neededWare(who, treats, names, day, any); got != "" {
			if w, _ := b.wareNamed(treats, got); wareUse(w) != wareTreat && wareUse(w) != wareStaple {
				t.Fatal("low, and they bought", got)
			}
		}
	}
	// Nothing they can afford: nothing bought.
	if got := b.neededWare(who, grocer, names, day, func(string, int64, bool) bool { return false }); got != "" {
		t.Fatal("bought what they couldn't afford:", got)
	}
}

// A gift is bought for the one they're fondest of, carried, handed over
// when they meet, and warms the one given it (shop_needs.go).
func TestGiftsBoughtAndGiven(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var a, z string
	for _, id := range b.sortedActors() {
		if id == b.playerID() || b.isChild(id) {
			continue
		}
		if a == "" {
			a = id
		} else if z == "" && b.knowsForTalk(a, id) {
			z = id
		}
	}
	if z == "" {
		t.Skip("no two who know each other")
	}
	withTraits(b, a, func(e *SpatialEntity) { e.Warm, e.Affection = maxStat, map[string]int{z: likedLevel + 3} })
	day := int64(-1)
	for d := int64(1); d < 40 && day < 0; d++ {
		if b.giftFor(a, d) == z {
			day = d
		}
	}
	if day < 0 {
		t.Fatal("a warm friend never thought of a gift")
	}
	shop, names := shopSelling(b, wareGift)
	if shop == nil {
		t.Fatal("no shop sells gifts")
	}
	got := b.neededWare(a, shop, names, day, func(string, int64, bool) bool { return true })
	if w, _ := b.wareNamed(shop, got); wareUse(w) != wareGift && wareUse(w) != wareHobby {
		t.Fatal("bought", got, "not a gift")
	}
	item := "test/gift"
	b.Entities[item] = SpatialEntity{Kind: Item, Portable: true, Name: got, Placement: Placement{HolderID: a}}
	b.boughtFor(a, item, shop, day)
	if w, _ := b.wareNamed(shop, got); wareUse(w) == wareGift && b.Entities[item].GiftFor != z {
		t.Fatal("the gift doesn't remember who it's for")
	}
	it := b.Entities[item]
	it.GiftFor = z
	b.Entities[item] = it
	before := b.Entities[z].Affection[a]
	b.receivedGift(Event{Kind: "item_given", ActorID: a, Tick: tickAt(day, 12*60), Payload: EventPayload{Target: item, HolderID: z, Body: "gift"}})
	warmed := b.Entities[z].Affection[a] > before || b.Entities[z].HalfWarm[a] // One who clashes with them warms by half a step (kinship.go).
	if !warmed || b.Entities[a].Bonds[z].GiftDay != day || b.Entities[item].GiftFor != "" {
		t.Fatal("a gift taken changed nothing")
	}
	if b.giftFor(a, day+1) == z {
		t.Fatal("another gift the next day")
	}
}
