// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A crafty townsperson buys something to make a present of, makes it at home
// in the evening, and gives it to whoever it was for.
func TestTownsfolkMakePresents(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	crafty, grown, maker := 0, 0, ""
	for _, id := range b.sortedActors() {
		if !b.isTownsfolk(id) || b.isChild(id) {
			continue
		}
		grown++
		if b.crafty(id) {
			crafty++
			if maker == "" && !b.isFamily(id, me) {
				maker = id
			}
		}
	}
	t.Log(crafty, "of", grown, "are crafty")
	if crafty == 0 || crafty*2 > grown {
		t.Fatal("too few or too many")
	}

	// They've somebody in mind, and want the cloth.
	introduce(b, maker, me)
	withTraits(b, maker, func(e *SpatialEntity) { e.Affection, e.Partner = map[string]int{me: maxStat}, "" })
	day := int64(-1)
	for d := range int64(60) {
		if b.giftFor(maker, d+2) == me {
			day = d + 2
			break
		}
	}
	if day < 0 || !b.wantsToMake(maker, "bolt of cloth", day) || b.wantsToMake(maker, "tin of paint", day) {
		t.Fatal("never wanted to make anything", day)
	}

	// Bought, and carried home.
	b.now = tickAt(day, 18*60+5)
	home := b.homeOf(maker)
	freeAt(b, maker, home.Entry)
	bolt := "town/ware-test"
	b.Entities[bolt] = SpatialEntity{Kind: Item, Name: "bolt of cloth", Portable: true, GiftFor: me, Placement: Placement{HolderID: maker}}
	withTraits(b, maker, func(e *SpatialEntity) { e.Shopping, e.Strength = true, 6 })
	if _, gives := b.giftTurn(maker, b.Entities[maker], b.now); gives {
		t.Error("gave the bolt of cloth itself")
	}
	apply := func() {
		effect := b.homeMaking(maker, b.Entities[maker])
		if effect.kind == "" {
			t.Fatal("didn't make it")
		}
		event := Event{Kind: effect.kind, ActorID: maker, Tick: b.now, Payload: effect.payload}
		if effect.kind == thingMade {
			b.madeThing(event, &effect.entity)
		}
		b.Entities[maker] = effect.entity
	}
	apply() // Begun, and the first choice is theirs to leave.
	apply()
	present := ""
	for id, e := range b.Entities {
		if e.MadeBy == maker && e.GiftFor == me && e.Placement.HolderID == maker {
			present = id
		}
	}
	if present == "" || !b.Entities[bolt].Gone {
		t.Fatal("no present, or the cloth's still there", present)
	}
	t.Log("made a", b.Entities[present].Name, b.Entities[present].Finish)

	// Given, when they meet.
	freeAt(b, me, b.Entities[maker].Placement.Cell)
	freeAt(b, maker, b.Entities[maker].Placement.Cell)
	if effect, gives := b.giftTurn(maker, b.Entities[maker], b.now); !gives || effect.payload.Target != present {
		t.Error("didn't give it")
	}

	// One they made warms more people than one they bought.
	warmer := 0
	for n := range int64(100) {
		if b.check("present/made/"+me+"/"+maker, uint64(n), madeAt, modifier(b.Entities[me].Warm)) {
			warmer++
		}
	}
	if warmer == 0 || warmer == 100 {
		t.Error("everybody minds the same", warmer)
	}

	// The player can sew at home, but not work iron there.
	mine := b.homeOf(me)
	freeAt(b, me, mine.Entry)
	if here, open := b.makesAt(me, b.recipeFor("apron")); !here || !open {
		t.Error("can't sew at home")
	}
	if here, _ := b.makesAt(me, b.recipeFor("fire poker")); here {
		t.Error("forged at the kitchen table")
	}
}
