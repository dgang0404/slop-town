// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Clothes get dirty a little at a time, wash clean at home or at the laundry,
// and count for charm: one more when just washed, one less when very dirty.
func TestTheLaundry(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	bz := b.laundry()
	if bz == nil {
		t.Fatal("no laundry in a big town")
	}
	me := b.playerID()
	put := func(floorAt CellPosition) {
		e := c.town.Entities[me]
		e.Placement, e.Seated, e.BusyWith, e.BusyUntil, e.Asleep, e.WakeAt = Placement{Cell: floorAt}, false, "", 0, false, 0
		c.town.Entities[me] = e
	}
	n := 0
	submit := func(action ActionKind, body string) Result {
		t.Helper()
		n++
		r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("l-", n), action, ActionArgs{Body: body}))
		if strings.ContainsAny(r.Message, "{}|") {
			t.Fatal("unfilled:", r.Message)
		}
		return r
	}
	c.clock.tick = tickAt(2, 11*60)
	b.now = c.clock.tick
	e := b.Entities[me]
	e.Charm, e.Glow, e.Money, e.Soil = 5, 0, 50, 3
	b.Entities[me] = e

	// What dirties them, each once a day.
	b.soiled(&e, soiledByWork, soilOfWork)
	b.soiled(&e, soiledByWork, soilOfWork)
	b.soiled(&e, soiledByEarth, soilOfDay)
	if e.Soil != 6 {
		t.Error("soil", e.Soil)
	}
	plain := b.charmNow(e)
	e.Soil = soilMost
	dirty := b.charmNow(e)
	e.Soil, e.FreshUntil = 0, b.now+10
	fresh := b.charmNow(e)
	if dirty != plain-1 || fresh != plain+1 {
		t.Error("charm plain", plain, "dirty", dirty, "fresh", fresh)
	}

	// At home: free, and hours to dry.
	put(b.homeOf(me).Entry)
	r := submit(ActionLaunder, "")
	w := c.town.Entities[me].Washing
	if r.Status != "accepted" || w == nil || w.Ready < c.clock.tick+200 || c.town.Entities[me].Money != 50 {
		t.Fatal(r.Status, r.Message, w)
	}
	t.Log(r.Message)
	if r := submit(ActionCollect, ""); r.Status == "accepted" {
		t.Error("collected wet")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
	c.clock.tick = w.Ready + 1
	c.town.now = c.clock.tick
	if r = submit(ActionCollect, ""); r.Status != "accepted" || c.town.Entities[me].Washing != nil || !c.town.clothesFresh(c.town.Entities[me]) {
		t.Fatal(r.Status, r.Message)
	}
	t.Log(r.Message, c.town.clothesLook(me))

	// At the laundry: a coin to do it yourself, a bit more to leave it.
	for _, how := range []string{"", launderLeft} {
		b = c.town
		c.clock.tick = tickAt(4, 10*60)
		if how == launderLeft {
			c.clock.tick = tickAt(5, 10*60)
		}
		b.now = c.clock.tick
		put(b.counterOf(bz))
		keeper := b.Entities[bz.Worker]
		keeper.Placement, keeper.Asleep, keeper.BusyWith, keeper.BusyUntil = Placement{Cell: b.counterOf(bz)}, false, "", 0
		b.Entities[bz.Worker] = keeper
		e = b.Entities[me]
		e.Soil, e.Washing, e.Money = 7, nil, 50
		b.Entities[me] = e
		if len(b.launderOptions(me)) != 2 {
			t.Fatal("options", b.launderOptions(me), b.staffedNow(bz), b.shopOpen(bz, b.now))
		}
		effect, no := b.planLaunder(me, e, how)
		if no != nil {
			t.Fatal(no)
		}
		total := b.moneyTotal()
		after := effect.entity
		b.laundryPaid(Event{ActorID: me, Payload: effect.payload}, &after)
		b.Entities[me] = after
		if after.Money != 50-b.launderPrice(how) || b.moneyTotal() != total || after.Soil != 0 || after.Washing.Floor != bz.FloorID {
			t.Error(how, after.Money, b.moneyTotal(), total, after.Washing)
		}
		t.Log(effect.message, "|", strings.Join(b.laundryLines(me, b.now), " | "))
		b.now = after.Washing.Ready
		if b.shopOpen(bz, b.now) && b.staffedNow(bz) && !b.canCollect(me) {
			t.Error("not ready when it said")
		}
	}
}

// The laundry's own work goes out: sheets to the inn, and to the hospital on
// some days, with its bandages on the rest.
func TestCleanSheetsGoOut(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownLarge, 0, -1, nil).town
	if ward := b.publicPlace("hospital"); ward != nil {
		sent := map[string]int{}
		for day := int64(1); day <= 60; day++ {
			_, goods, _ := b.supplierOn(ward, day)
			sent[goods]++
		}
		t.Log(sent)
		if sent[cleanSheets] < 8 || sent[cleanSheets] > 45 || len(sent) != 2 {
			t.Error("the hospital gets", sent)
		}
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == townInnKind || bz.Kind == bathsKind {
			from, goods, ok := b.supplierOf(bz)
			t.Log(bz.Kind, goods, ok)
			if !ok || from.kind != laundryKind {
				t.Error(bz.Kind, "gets", goods)
			}
		}
	}
}

// Townsfolk keep up with their washing, by their own nature: over three weeks
// most wash, few get very dirty, and nobody's washing is lost.
func TestTownsfolkWashTheirClothes(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	var people []string
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && b.homeOf(id) != nil {
			people = append(people, id)
		}
	}
	washed, dirtyDays, freshDays := map[string]bool{}, 0, 0
	const days = 21
	for day := int64(2); day < 2+days; day++ {
		for minute := int64(8 * 60); minute < 21*60; minute++ {
			for _, id := range people { // Everyone at home, awake and free: only their washing is tried.
				e := b.Entities[id]
				if minute == 8*60 {
					e.Placement, e.Asleep, e.WakeAt, e.BusyWith, e.BusyUntil, e.WalkWith = Placement{Cell: b.homeOf(id).Entry}, false, 0, "", 0, nil
					e.Pause.Until = 0
					b.Entities[id] = e
				}
			}
			b.clothesRounds(tickAt(day, minute))
		}
		b.now = tickAt(day, 21*60)
		for _, id := range people {
			e := b.Entities[id]
			if e.Washing != nil {
				washed[id] = true
			}
			if b.clothesDirty(e) {
				dirtyDays++
			}
			if b.clothesFresh(e) {
				freshDays++
				washed[id] = true
			}
		}
	}
	all := len(people) * days
	t.Log(len(washed), "of", len(people), "washed; very dirty", dirtyDays, "fresh", freshDays, "of", all, "days")
	if len(washed) < len(people)*3/4 || dirtyDays == 0 || dirtyDays > all/4 || freshDays == 0 || freshDays > all/3 {
		t.Error("washing goes wrong")
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
}
