// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// familyHouse is a family's house whose door is the nearest to its own step, or -1.
func familyHouse(b *Town) int {
	was := b.Entities[player]
	defer func() { b.Entities[player] = was }()
	return slices.IndexFunc(b.Homes, func(h Home) bool {
		e := was
		e.Placement = Placement{Cell: h.Outside}
		b.Entities[player] = e
		return len(h.Members) > 2 && h.Over == "" && !b.castHome(&h) && b.buildingAt(player) == h.Door
	})
}

// A family's house comes down by hand: they get out, sleep at the shelter, are
// angry about it, and live there again once the council's put it back.
func TestTakingAHouseDown(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	i := familyHouse(b)
	if i < 0 || b.publicPlace(shelterKind) == nil {
		t.Fatal("no family, or no shelter")
	}
	h := b.Homes[i]
	family := slices.Clone(h.Members)
	withTraits(b, player, func(e *SpatialEntity) { e.Placement, e.Strength = Placement{Cell: h.Outside}, maxStat })
	for _, id := range family {
		withTraits(b, id, func(e *SpatialEntity) { e.Placement, e.Asleep = Placement{Cell: h.Entry}, false })
		b.Entities[id] = func() SpatialEntity { e := b.Entities[id]; e.Affection, e.AffectionFade = nil, nil; return e }()
	}
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	if b.buildingAt(player) != h.Door {
		t.Fatal("not at the door")
	}
	said := map[string]bool{}
	do := func(what string) *actionFailure {
		t.Helper()
		b.now++
		effect, no := b.planTakeDown(player, b.Entities[player], what)
		if no != nil {
			return no
		}
		e := effect.entity
		b.workedOnRuin(Event{ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
		e.BusyWith, e.BusyUntil, e.Hurt = "", 0, 0
		b.Entities[player] = e
		if !said[effect.message] {
			said[effect.message] = true
			t.Log(effect.message)
		}
		return nil
	}
	if do(ruinSalvage) == nil || do(ruinAgain) == nil {
		t.Fatal("rubble at a standing house")
	}
	for n := 0; !b.ruined(h.Door); n++ {
		if no := do(""); no != nil || n > 80 {
			t.Fatal(no, b.Ruins)
		}
		if n == 0 {
			t.Log(b.ruinLook(h.Door), b.Ruins[h.Door])
		}
	}
	if do("") == nil {
		t.Fatal("took down rubble")
	}
	for _, id := range family {
		e := b.Entities[id]
		if e.Placement.Cell != h.Outside || !b.shelterGuest(id) || !b.distrusts(id, player) {
			t.Fatal(id, "is", e.Placement.Cell, e.Trust[player], b.shelterGuest(id))
		}
		if _, no := b.goHome(id, e); no == nil || !strings.Contains(no.message, "rubble") {
			t.Fatal("went home to rubble", no)
		}
	}
	left := b.Ruins[h.Door].Left
	do(ruinSalvage)
	if b.Ruins[h.Door].Left != left-1 {
		t.Fatal("nothing was salvaged")
	}
	saved := 0
	for _, e := range b.Entities {
		if e.Gathered {
			saved++
		}
	}
	t.Log("saved", saved, b.ruinLook(h.Door))
	if saved == 0 {
		t.Fatal("nothing was saved")
	}
	if !restores(t, b, c) {
		t.Fatal("rubble doesn't save", b.Validate())
	}
	for day := int64(4); b.ruined(h.Door); day++ {
		if day > 12 {
			t.Fatal("never put back", b.Ruins)
		}
		b.now = tickAt(day, 11*60)
		b.ruinRounds(day)
		if b.Ruins[h.Door].Up > 0 {
			t.Log(day, b.ruinLook(h.Door), b.Ruins[h.Door])
			do(ruinAgain)
		}
	}
	if b.homeOf(family[0]).FloorID != h.FloorID || b.shelterGuest(family[0]) || len(b.Ruins) != 0 {
		t.Fatal("they don't live there again")
	}
	if _, no := b.goHome(family[0], b.Entities[family[0]]); no != nil {
		t.Fatal("can't go home", no)
	}
}

// A family whose house is down all find a bed at the shelter.
func TestANightWithAHouseDown(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	i := familyHouse(b)
	h := &b.Homes[i]
	family := slices.Clone(h.Members)
	b.keepRuin(h.Door, &Ruin{By: player, Need: 10, Goes: 10, Last: 1, Down: 1, Left: 10})
	b.comeDown([]*Home{h}, nil, player)
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	slept := map[string]bool{}
	c.clock.tick = tickAt(1, 18*60) // The evening and the night: when a home is missed.
	b.now = c.clock.tick
	// Late sleepers can set off just before 1 am. Allow an hour for the walk and finding a bed.
	until := tickAt(1, 25*60)
	for _, id := range family {
		until = max(until, b.bedTick(id, 1)+60)
	}
	for minute := 0; c.clock.Tick() < until && len(slept) < len(family); minute++ {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if b := c.town; b.ruined(b.Homes[i].Door) {
			for _, id := range family {
				e := b.Entities[id]
				if h := b.homeAt(e.Placement.Cell); h != nil && h.FloorID == b.Homes[i].FloorID {
					t.Fatal(id, "walked into rubble at", b.ClockMinute(c.clock.Tick()))
				}
				if e.Asleep && b.atShelter(id) {
					slept[id] = true
				}
			}
		}
	}
	t.Log(len(slept), "of", len(family), "slept at the shelter", c.town.Ruins)
	if len(slept) != len(family) {
		for _, id := range family {
			e := c.town.Entities[id]
			t.Log(id, c.town.isChild(id), e.Asleep, e.Placement.Cell, e.BusyWith)
		}
		t.Fatal("some of them had nowhere to sleep")
	}
}

// A shop comes down with the flat over it: it's shut, its people are off work,
// those who care to come and help, and then it's open again.
func TestTakingAShopDown(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	var shop *Business
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if h := slices.IndexFunc(b.Homes, func(h Home) bool { return h.Over == bz.FloorID && len(h.household()) > 0 }); h < 0 || b.notShop(bz) || bz.Shut || len(bz.Helpers) == 0 || !standsAlone(bz) {
			continue
		}
		withTraits(b, player, func(e *SpatialEntity) { e.Placement, e.Strength = Placement{Cell: bz.Outside}, maxStat })
		if b.buildingAt(player) == bz.Door {
			shop = bz
			break
		}
	}
	if shop == nil {
		t.Skip("no shop with people over it")
	}
	door, keeper := shop.Door, shop.Worker
	homes, _ := b.ruinPlace(door)
	upstairs := homes[0].household()[0]
	withTraits(b, keeper, func(e *SpatialEntity) { e.Placement, e.Asleep = Placement{Cell: shop.Entry}, false })
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	do := func(what string) *actionFailure {
		b.now++
		effect, no := b.planTakeDown(player, b.Entities[player], what)
		if no != nil {
			return no
		}
		e := effect.entity
		b.workedOnRuin(Event{ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
		e.BusyWith, e.BusyUntil, e.Hurt = "", 0, 0
		b.Entities[player] = e
		return nil
	}
	for n := 0; !b.shopDown(shop); n++ {
		what := b.shopName(shop) // A house has the same step.
		if n > 0 {
			what = "" // Begun on, it needn't be said.
		}
		if no := do(what); no != nil && b.Ruins[door].Goes > 0 || n > 120 {
			t.Fatal(no, b.Ruins)
		}
	}
	t.Log(b.shopName(shop), b.Ruins[door])
	if !b.homeRuined(upstairs) || !b.shelterGuest(upstairs) || !b.distrusts(keeper, player) || b.Entities[keeper].Placement.Cell != shop.Outside {
		t.Fatal("the shop's people, or those over it, are as they were")
	}
	if b.openAt(shop, b.now) || b.shopOpen(shop, b.now) || !b.offWork(keeper, 3) {
		t.Fatal("open for business")
	}
	if _, no := b.enterBusiness(player, b.Entities[player], shop); no == nil {
		t.Fatal("went into rubble")
	} else {
		t.Log(no.message)
	}
	if _, no := b.planBreakPart(player, b.Entities[player], "window"); no == nil {
		t.Fatal("broke the window of a heap")
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	for day := int64(4); b.Ruins[door].Up == 0; day++ {
		b.now = tickAt(day, 10*60)
		b.ruinRounds(day)
	}
	came := 0
	for day := townDay(b.now); day < townDay(b.now)+20; day++ {
		for _, id := range staffOf(shop) {
			withTraits(b, id, func(e *SpatialEntity) { e.Placement, e.Asleep = Placement{Cell: shop.Outside}, false })
			effect, ok := b.ruinTurn(id, b.Entities[id], tickAt(day, 10*60), func(p Proposal) spatialEffect {
				effect, no := b.planTakeDown(id, b.Entities[id], p.Args.Body)
				if no != nil {
					t.Fatal(no)
				}
				return effect
			})
			if ok && effect.kind == ruinWorked {
				came++
			}
		}
	}
	t.Log(came, "goes by its own people over twenty mornings")
	if came == 0 {
		t.Fatal("nobody came to help")
	}
	for day := townDay(b.now) + 1; b.shopDown(shop); day++ {
		b.ruinRounds(day)
	}
	if b.homeRuined(upstairs) || b.closedForAWhile(shop) {
		t.Fatal("it isn't back")
	}
}

// A working day in a town with four shops down, the inn among them: nobody
// walks into the rubble, and somebody who works at one comes to help.
func TestADayWithShopsDown(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	var down []string
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) || bz.Shut || !standsAlone(bz) || len(bz.Helpers) == 0 || len(down) == 3 && bz.Kind != townInnKind || len(down) == 4 {
			continue
		}
		homes, _ := b.ruinPlace(bz.Door)
		b.keepRuin(bz.Door, &Ruin{By: player, Need: 12, Goes: 12, Last: 1, Down: 1, Up: 1})
		b.comeDown(homes, bz, player)
		down = append(down, bz.FloorID)
		t.Log(b.shopName(bz), len(bz.Helpers)+1, "work there")
	}
	c.clock.tick = tickAt(1, 9*60+30)
	b.now = c.clock.tick
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	helped := map[string]bool{}
	for minute := 0; minute < 6*60; minute++ {
		if result := c.Submit(player, spatialProposal(c, fmt.Sprint("day-", minute), ActionWait, ActionArgs{})); result.Status != "accepted" {
			t.Fatal(minute, result)
		}
		b := c.town
		for _, floor := range down {
			if bz := b.businessOn(floor); b.shopDown(bz) && len(b.peopleOn(floor)) > 0 {
				t.Fatal(b.peopleOn(floor), "in the rubble of", b.shopName(bz), "at", b.ClockMinute(c.clock.Tick()))
			}
		}
		for id, e := range b.Entities {
			if id != player && e.BusyWith == ActionTakeDown {
				helped[id] = true
			}
		}
	}
	t.Log(len(helped), "came to help", c.town.Ruins)
	if len(helped) == 0 {
		t.Fatal("nobody came")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}
