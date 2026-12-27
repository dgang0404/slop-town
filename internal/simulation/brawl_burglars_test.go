// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A door gives or holds by who's at it; what's inside is taken from those who
// live there, found missing when they're next in, and sold to a fence only.
func TestBreakingIn(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, other := brawlTown(t)
	var home Home
	for _, h := range c.town.Homes {
		if h.Door != "" && !h.Vacant && !h.livesIn(player) && !h.livesIn(other) {
			home = h
			break
		}
	}
	if home.Door == "" {
		t.Fatal("no home to try")
	}
	out := func(money func(int64) int64) { // All of them out.
		for _, id := range home.household() {
			withTraits(c.town, id, func(e *SpatialEntity) {
				e.Placement, e.Money = Placement{Cell: c.town.Entities[other].Placement.Cell}, money(e.Money)
			})
		}
	}
	out(func(int64) int64 { return 5000 }) // With money put by.
	ready := func(b *Town, strength int) {
		withTraits(b, player, func(e *SpatialEntity) {
			e.Placement, e.Fingers, e.BrokeDay, e.Strength = Placement{Cell: home.Outside}, 1, 0, strength
		})
	}
	b := c.town
	b.now = c.clock.Tick()
	in := func(strength int) (n int) {
		for range 300 {
			b.now++
			ready(b, strength)
			effect, failure := b.planBreakIn(Observation{ObserverID: player}, b.Entities[player], home.Door)
			if failure != nil {
				t.Fatal(failure)
			}
			if effect.payload.Body == breakIn {
				n++
			}
		}
		return n
	}
	strong, weak := in(10), in(1)
	t.Log("in, of 300: strong", strong, "weak", weak)
	if strong <= weak || weak == 0 || strong == 300 {
		t.Fatal(strong, weak)
	}
	b.now = 0
	for range 40 {
		ready(c.town, 10)
		if r := submit(ActionBreakIn, ActionArgs{Target: home.Door}); r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		if c.town.Entities[player].BrokeIn != "" {
			break
		}
	}
	had, total := c.town.Entities[player].Money, int64(0)
	for _, id := range home.household() {
		total += c.town.Entities[id].Money
	}
	for range 60 {
		if c.town.Entities[player].Finds == mostFinds {
			break
		}
		out(func(has int64) int64 { return has }) // Nobody walks in on it.
		if r := submit(ActionRansack, ActionArgs{}); r.Status != "accepted" {
			t.Fatal(r.Message)
		}
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	took := c.town.Entities[player].Money - had
	for _, id := range home.household() {
		total -= c.town.Entities[id].Money
	}
	hot := c.town.carriesHot(player)
	if took <= 0 || took != total || hot == "" {
		t.Fatal("took", took, "they lost", total, "thing", hot)
	}
	if r := submit(ActionRansack, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("no end to it")
	}
	// Whoever lives there comes in, once the thief's away.
	out(func(has int64) int64 { return has })
	submit(ActionGoOut, ActionArgs{})
	b = c.town
	g := b.Burglaries[len(b.Burglaries)-1]
	if g.Thief != player || g.Money != took || g.Thing == "" || g.Found != 0 {
		t.Fatal(g)
	}
	who := home.household()[0]
	withTraits(b, who, func(e *SpatialEntity) { e.Placement, e.Asleep = Placement{Cell: home.Entry}, false })
	b.watchHouses(c.clock.Tick())
	if b.Burglaries[len(b.Burglaries)-1].Found == 0 || !strings.Contains(b.burgledTold(who, c.clock.Tick()), "Somebody's been in") {
		t.Fatal("never found out")
	}
	// Sold: not to just anyone.
	b.now = c.clock.Tick()
	cell := b.Entities[player].Placement.Cell
	sell := func(crook string, money int64) (spatialEffect, *actionFailure) {
		withTraits(b, other, func(e *SpatialEntity) {
			e.Placement, e.Crook, e.Money, e.Asleep, e.Hurt = Placement{Cell: cell}, crook, money, false, 0
		})
		return b.planSell(Observation{ObserverID: player}, b.Entities[player], hot, other)
	}
	if effect, failure := sell("", 5000); failure != nil || effect.kind != "hot_offered" || effect.payload.Body != "refused" {
		t.Fatal(effect.kind, effect.payload, failure)
	}
	if _, failure := sell(crookFence, 0); failure == nil {
		t.Fatal("bought with nothing")
	}
	effect, failure := sell(crookFence, 5000)
	if failure != nil || effect.kind != "hot_sold" || int64(effect.payload.Value) >= b.Entities[hot].Worth {
		t.Fatal(effect.kind, effect.payload, failure)
	}
	had = b.Entities[player].Money
	b.sold(Event{Kind: effect.kind, ActorID: player, Payload: effect.payload})
	if b.Entities[player].Money != had+int64(effect.payload.Value) || !b.Entities[hot].Gone {
		t.Fatal("not sold")
	}
}

// Somebody at home finds a burglar at it, and it's a matter for the law.
func TestABurglarIsFoundAtIt(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, _, _ := brawlTown(t)
	b := c.town
	i := slices.IndexFunc(b.Homes, func(h Home) bool { return h.Door != "" && !h.Vacant && !h.livesIn(player) })
	h := b.Homes[i]
	who := h.household()[0]
	withTraits(b, who, func(e *SpatialEntity) { e.Placement, e.Asleep = Placement{Cell: h.Entry}, false })
	withTraits(b, player, func(e *SpatialEntity) { e.Placement, e.BrokeIn = Placement{Cell: h.Entry}, h.FloorID })
	b.now = c.clock.Tick()
	before := len(b.Fights)
	b.watchHouses(b.now)
	if !b.Entities[player].FoundOut || len(b.Fights) != before+1 || b.Entities[who].Trust[player] >= 0 {
		t.Fatal(b.Entities[player].FoundOut, len(b.Fights), b.Entities[who].Trust)
	}
	if b.watchHouses(b.now); len(b.Fights) != before+1 {
		t.Fatal("found twice")
	}
}

// A big town has its burglars and a fence in a shop, and they work: homes are
// done over now and then, and never an officer's doing.
func TestTheTownsBurglars(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, brawlPack(t)).town
	burglar, fences := "", 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		switch b.Entities[id].Crook {
		case crookBurglar:
			burglar = id
		case crookFence:
			if fences++; b.workplaceOf(id) == nil {
				t.Fatal("a fence with no shop")
			}
		}
	}
	if burglar == "" || fences == 0 || b.isOfficer(burglar) || b.isChild(burglar) {
		t.Fatal("burglar", burglar, "fences", fences)
	}
	jobs := 0
	for day := int64(2); day < 62; day++ {
		if door := b.casing(burglar, day); door != "" {
			h, _ := b.homeBehind(door)
			if h != b.Home && slices.ContainsFunc(h.household(), func(m string) bool { return b.likes(burglar, m) || m == burglar || b.isOfficer(m) }) {
				t.Fatal("wrong door", door)
			}
			if b.chance("burgles/"+burglar, uint64(day), uint64(b.numberOf(burglar, burglesEvery)), 1) {
				jobs++
			}
		}
	}
	t.Log("fences", fences, "days out in sixty", jobs)
	if jobs < 2 || jobs > 30 {
		t.Fatal(jobs)
	}
}

// One job from start to end by the burglar's own turns: out, down the street,
// in, through the drawers and away, then to the fence with what came of it.
func TestABurglarsDay(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, brawlPack(t)).town
	id, fence := "", b.fence()
	for n := 1; n <= b.townsfolkCount() && id == ""; n++ {
		if who := b.TownsfolkID(n); b.Entities[who].Crook == crookBurglar {
			id = who
		}
	}
	shop := b.workplaceOf(fence)
	b.now = tickAt(2, 11*60)
	door := b.casing(id, 2)
	h, _ := b.homeBehind(door)
	if h == b.Home {
		t.Fatal("the player's own")
	}
	for _, m := range h.household() { // All out.
		withTraits(b, m, func(e *SpatialEntity) { e.Placement, e.Money = Placement{Cell: b.Businesses[0].Entry}, 5000 })
	}
	withTraits(b, fence, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.Money = Placement{Cell: b.counterOf(shop)}, false, 5000
	})
	withTraits(b, id, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.Fingers, e.Strength, e.Money, e.Casing, e.CasedDay = Placement{Cell: b.homeOf(id).Entry}, false, 10, 10, 0, door, 2
	})
	kinds := map[string]int{}
	for range 2000 {
		if kinds["hot_sold"] > 0 {
			break
		}
		b.now++
		if minute := b.ClockMinute(b.now); minute < 11*60 || minute > 16*60 || b.Entities[id].BrokeIn == "" && b.carriesHot(id) == "" && (b.Entities[id].BrokeDay == townDay(b.now) || !b.freeForTrip(id)) {
			b.now = tickAt(townDay(b.now)+1, 11*60) // It held, they're at work, or the day's over: another day, the same door.
			withTraits(b, id, func(e *SpatialEntity) { e.Casing, e.CasedDay = door, townDay(b.now) })
		}
		effect, ok := b.burglarTurn(id, b.Entities[id], func(p Proposal) spatialEffect {
			p.Scope = Scope{"town", "main"}
			effect, _ := b.resolveSpatial(id, p)
			return effect
		})
		if !ok {
			continue
		}
		kinds[effect.kind]++
		if effect.entityID != "" {
			b.Entities[effect.entityID] = effect.entity
		}
		event := Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload}
		b.burgled(event)
		b.askedPicks(event)
		b.sold(event)
	}
	t.Log(kinds, b.Burglaries, "money", b.Entities[id].Money)
	if kinds["door_forced"] == 0 || kinds["place_ransacked"] < 2 || kinds["hot_sold"] != 1 || kinds["picks_bought"] > 1 || len(b.Burglaries) == 0 || b.Entities[id].Money <= b.Burglaries[0].Money {
		t.Fatal("no job done", b.Entities[id].Casing, b.Entities[id].BrokeIn, b.carriesHot(id), b.freeForTrip(id), b.openAt(shop, b.now))
	}
}

// A shop that's shut loses its till's money and something off the shelf, not
// its workers' own money.
func TestAShopIsBurgled(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, _, _ := brawlTown(t)
	b := c.town
	var bz *Business
	for i := range b.Businesses {
		if s := &b.Businesses[i]; s.Door != "" && !b.notShop(s) && !s.Shut && len(b.waresOf(s)) > 0 {
			bz = s
			break
		}
	}
	b.now = tickAt(3, 3*60)
	b.putOut(bz, b.waresOf(bz)[0], 1)
	bz.Money = 5000
	savings := func() (n int64) {
		for _, id := range staffOf(bz) {
			n += b.Entities[id].Money
		}
		return n
	}
	theirs, till, had := savings(), bz.Money, b.Entities[player].Money
	b.Burglaries = []Burglary{{Floor: bz.FloorID, Thief: player, Tick: b.now}}
	withTraits(b, player, func(e *SpatialEntity) {
		e.Placement, e.BrokeIn, e.Strength, e.Fingers = Placement{Cell: bz.Entry}, bz.FloorID, 10, 10
	})
	for range 60 {
		b.now++
		effect, failure := b.planRansack(player, b.Entities[player])
		if failure != nil {
			break
		}
		b.Entities[player] = effect.entity
		b.burgled(Event{Kind: effect.kind, ActorID: player, Tick: b.now, Payload: effect.payload})
	}
	took := b.Entities[player].Money - had
	hot := b.carriesHot(player)
	if took <= 0 || till-bz.Money != took || savings() != theirs || hot == "" || b.Entities[hot].ForSale != "" || b.Entities[hot].Worth <= 0 {
		t.Fatal("took", took, "till", bz.Money, "theirs", theirs, savings(), "thing", hot)
	}
}
