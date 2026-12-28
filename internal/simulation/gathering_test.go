// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// siteTown is a big town's trail site to gather at, with the player in it and
// the place at work.
func siteTown(t *testing.T) (*Coordinator, *Business, Gathering) {
	t.Helper()
	for _, seed := range []int64{7, 14, 21, 28} {
		c := townWith(t, seed, TownLarge, 0, -1, nil)
		for i := range c.town.Businesses {
			bz := &c.town.Businesses[i]
			for _, g := range gatherings {
				if g.Site == bz.Kind {
					c.clock.tick = tickAt(3, 11*60)
					c.town.now = c.clock.tick
					freeAt(c.town, c.town.playerID(), c.town.counterOf(bz))
					return c, bz, g
				}
			}
		}
	}
	t.Fatal("no town with a site")
	return nil, nil, Gathering{}
}

func TestGathering(t *testing.T) {
	t.Parallel()
	c, bz, g := siteTown(t)
	b := c.town
	me := b.playerID()
	e := b.Entities[me]
	e.Strength = 9
	b.Entities[me] = e
	if len(b.canGather(me)) == 0 {
		t.Fatal("nothing offered at the", bz.Kind)
	}
	r := c.Submit("town/player", spatialProposal(c, "gather", ActionGather, ActionArgs{Body: g.ID}))
	t.Log(bz.Kind, r.Message)
	b = c.town
	if r.Status != "accepted" || strings.ContainsAny(r.Message, "{}") || b.Entities[me].GatherTimes != 1 || !restores(t, b, c) {
		t.Fatal(r.Status, r.Message, b.Validate())
	}

	// How it goes, by hand and with the tool.
	count := func(tool bool) (none, one, two int) {
		id := "town/test-" + g.Tool
		if tool {
			b.Entities[id] = SpatialEntity{Kind: Item, Name: g.Tool, Portable: true, Material: "steel", Weight: 1, Placement: Placement{HolderID: me}}
		} else {
			delete(b.Entities, id)
		}
		for n := range int64(200) {
			b.now = tickAt(3, 600) + n
			actor := b.Entities[me]
			actor.Strength, actor.GatherDay, actor.Placement = 10, 0, Placement{Cell: b.counterOf(bz)}
			actor.Hungry, actor.DaysUnfed, actor.WokeAt, actor.AteBy, actor.Exhausted, actor.Groggy, actor.Fatigue = false, 0, b.now-60, b.now, false, false, 0
			b.Entities[me] = actor
			effect, no := b.planGather(me, actor, g.ID)
			if no != nil {
				t.Fatal(no.message)
			}
			switch effect.payload.Value {
			case 0:
				none++
			case 1:
				one++
			default:
				two++
			}
		}
		return
	}
	for id, item := range b.Entities { // Empty hands.
		if item.Placement.HolderID == me {
			delete(b.Entities, id)
		}
	}
	none, one, two := count(false)
	t.Log("bare hands: nothing", none, "one", one, "two", two)
	if none == 0 || one == 0 || two != 0 {
		t.Error("bare hands")
	}
	n2, o2, t2 := count(true)
	t.Log("with a", g.Tool+": nothing", n2, "one", o2, "two", t2)
	if n2 >= none || t2 == 0 || one < 60 {
		t.Error("the tool doesn't help")
	}

	b.now = tickAt(5, 11*60) // A share a day, and it's work you get better at.
	share := b.gatherLeft(me)
	for range share {
		actor := b.Entities[me]
		b.gathered(Event{Kind: thingsDug, ActorID: me, Tick: b.now, Payload: EventPayload{Body: g.ID, Value: 1}}, &actor)
		b.Entities[me] = actor
	}
	if _, no := b.planGather(me, b.Entities[me], g.ID); share < 2 || no == nil || len(b.canGather(me)) != 0 {
		t.Error("no end to it", share)
	}
	if b.skillOf(me, gatherSkill) == 0 && b.Entities[me].Record.Skills[gatherSkill].Practice == 0 {
		t.Error("no practice")
	}
	raw := 0
	for id, item := range b.Entities {
		if rawThing(item) != nil && item.Placement.HolderID == me {
			raw++
			if b.madeOf(id, item) == nil || b.weightOf(id, item) < 2 {
				t.Error(id, item.Name, "made of nothing, or weighs nothing")
			}
		}
	}
	if raw != share {
		t.Error("holding", raw, "of", share)
	}
}

// Every raw thing has a trade in the shop list that buys it, and a trade
// that went without pays more, thinks better of whoever brought it, and has
// what it needed. No money is made or lost.
func TestSellingWhatYouGather(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	me := b.playerID()
	for _, g := range gatherings {
		if !slices.ContainsFunc(b.businessList(), func(k BusinessKind) bool { return slices.Contains(g.Buyers, k.ID) }) {
			t.Error("nobody buys a", g.Name)
		}
	}
	var bz *Business
	var g Gathering
	for i := range b.Businesses {
		for _, x := range gatherings {
			if slices.Contains(x.Buyers, b.Businesses[i].Kind) && b.Businesses[i].Worker != me {
				bz, g = &b.Businesses[i], x
			}
		}
	}
	if bz == nil {
		t.Fatal("nobody buys anything here")
	}
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	sell := func(short bool) int64 {
		b := c.town
		bz := b.businessOn(bz.FloorID)
		bz.Money = 200
		freeAt(b, me, b.counterOf(bz))
		freeAt(b, bz.Worker, b.counterOf(bz))
		b.Shortages = nil
		if short {
			b.Shortages = []Shortage{{Floor: bz.FloorID, Day: townDay(b.now), Goods: "what they needed", Other: b.Businesses[0].FloorID}}
		}
		id := "town/raw-1"
		b.RawMade = max(b.RawMade, 1)
		b.Entities[id] = SpatialEntity{Kind: Item, Name: g.Name, Portable: true, Gathered: true, Placement: Placement{HolderID: me}}
		if !b.canSellRaw(me, id, bz.Worker) {
			t.Fatal("not offered")
		}
		total, had := b.moneyTotal(), b.Entities[me].Money
		r := c.Submit("town/player", spatialProposal(c, "sell-"+map[bool]string{true: "short", false: "plain"}[short], ActionSell, ActionArgs{Target: id, Container: bz.Worker}))
		t.Log(r.Message)
		if r.Status != "accepted" || c.town.moneyTotal() != total || !c.town.Entities[id].Gone || strings.ContainsAny(r.Message, "{}") {
			t.Fatal(r.Status, r.Message, total, c.town.moneyTotal())
		}
		if short && c.town.wentWithoutToday(c.town.businessOn(bz.FloorID)) {
			t.Error("still going without")
		}
		return c.town.Entities[me].Money - had
	}
	plain, short := sell(false), sell(true)
	if plain < 1 || short <= plain || !restores(t, c.town, c) {
		t.Error("paid", plain, short, c.town.Validate())
	}
}
