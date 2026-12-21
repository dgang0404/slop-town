// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// The kitchen at the hall serves at midday and early evening: the player
// sits down to a meal there, fed and no longer hungry, once a sitting; on a
// day a food chain breaks it's a ration, which fills but lowers the mood.
func TestTheFreeKitchen(t *testing.T) {
	t.Parallel()
	c, day := meetingEveningIn(t, 42, TownLarge)
	b := c.town
	me := b.playerID()
	moveTo(b, me, Placement{Cell: b.hall().Entry})
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.Hungry, e.DaysUnfed, e.AteBy = false, 0, true, 2, 0 })
	b.now = tickAt(day, 8*60)
	if b.kitchenServing(b.now) || b.kitchenOffered(me) {
		t.Fatal("serving at breakfast")
	}
	noon := tickAt(day, int64(b.number(kitchenNoon))+5)
	c.clock.tick, b.now = noon, noon
	if !b.kitchenOffered(me) {
		t.Fatal("not serving at noon")
	}
	r := c.Submit(me, spatialProposal(c, "k-1", ActionKitchen, ActionArgs{}))
	if r.Status != "accepted" || !strings.Contains(r.Message, "at the long table") && !strings.Contains(r.Message, "ration") {
		t.Fatal(r)
	}
	e := c.town.Entities[me]
	if e.Hungry || e.DaysUnfed != 0 || e.AteBy == 0 {
		t.Fatal("not fed", e.Hungry, e.DaysUnfed)
	}
	c.town.now = c.clock.Tick()
	if c.town.kitchenOffered(me) {
		t.Fatal("served twice in a sitting")
	}
	if r := c.Submit(me, spatialProposal(c, "k-2", ActionKitchen, ActionArgs{})); r.Status == "accepted" {
		t.Fatal("a second plate")
	}
	// A ration day: the same meal, but plain, and a little lowering.
	found := false
	for d := int64(1); d < 40 && !found; d++ {
		if b.rationDay(d) {
			found = true
			b2 := c.town
			at := tickAt(d, int64(b2.number(kitchenEvening))+5)
			c.clock.tick, b2.now = at, at
			withTraits(b2, me, func(e *SpatialEntity) { e.AteBy, e.Mood = 0, 1 })
			moveTo(b2, me, Placement{Cell: b2.hall().Entry})
			r := c.Submit(me, spatialProposal(c, fmt.Sprint("k-r", d), ActionKitchen, ActionArgs{}))
			if r.Status != "accepted" || !strings.Contains(r.Message, "ration") || c.town.Entities[me].Mood != 0 {
				t.Fatal("a ration", r.Message, c.town.Entities[me].Mood)
			}
		}
	}
	if !found {
		t.Fatal("no food chain broke in forty days")
	}
	if !restores(t, c.town, c) {
		t.Fatal("not saved")
	}
}

// Hungry townsfolk with nothing at home, or a day without food, go along to
// the kitchen of their own accord and eat there.
func TestTheHungryGoToTheKitchen(t *testing.T) {
	t.Parallel()
	c, day := meetingEveningIn(t, 42, TownLarge)
	b := c.town
	me := b.playerID()
	var hungry []string
	for _, id := range b.Residents() {
		if id == me || b.isChild(id) || b.onCouncil(id) || b.homeOf(id) == nil || len(hungry) >= 3 {
			continue
		}
		hungry = append(hungry, id)
		withTraits(b, id, func(e *SpatialEntity) { e.Hungry, e.DaysUnfed, e.AteBy, e.Asleep, e.WakeAt = true, 1, 0, false, 0 })
		larder := b.larderOn(b.homeOf(id).FloorID) // Nothing at home.
		for fid, f := range b.Entities {
			if larder != "" && f.Placement.HolderID == larder && f.Food {
				f.Gone = true
				b.Entities[fid] = f
			}
		}
	}
	start := tickAt(day, int64(b.number(kitchenEvening))-30)
	c.clock.tick, b.now = start, start
	ate := map[string]bool{}
	for minute := 0; minute < 150; minute++ {
		c.Submit(me, spatialProposal(c, fmt.Sprint("w-", minute), ActionWait, ActionArgs{}))
		for _, e := range c.History() {
			if e.Kind == "kitchen_meal" {
				ate[e.ActorID] = true
			}
		}
	}
	n := 0
	for _, id := range hungry {
		if ate[id] {
			n++
			if c.town.Entities[id].DaysUnfed != 0 {
				t.Fatal("ate and still unfed", id)
			}
		}
	}
	if n == 0 {
		t.Fatal("nobody hungry went to the kitchen", hungry)
	}
}
