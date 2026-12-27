// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// opticianTown is a large town with an optician's open and staffed.
func opticianTown(t *testing.T) (*Coordinator, *Business) {
	t.Helper()
	for seed := range int64(12) {
		c := townWith(t, seed, TownLarge, 0, -1, nil)
		b := c.town
		bz := b.optician()
		if bz == nil {
			continue
		}
		at := tickAt(2, 11*60)
		c.clock.tick, b.now = at, at
		moveTo(b, bz.Worker, Placement{Cell: bz.Entry})
		withTraits(b, bz.Worker, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 })
		if b.shopOpen(bz, at) && b.staffedNow(bz) {
			return c, bz
		}
	}
	t.Fatal("no optician's in twelve towns")
	return nil, nil
}

// Tested, then a pair made up: they see as well as they should, the shop's
// paid, and it's only done once.
func TestAnEyeTest(t *testing.T) {
	t.Parallel()
	c, bz := opticianTown(t)
	b := c.town
	weak, have, grown := 0, 0, 0
	for _, id := range b.sortedActors() {
		if b.isChild(id) {
			continue
		}
		grown++
		if e := b.Entities[id]; e.WeakEyes > 0 {
			weak++
			if e.Glasses {
				have++
				continue
			}
			if e.Perception < 1 || worksAt(bz, id) {
				t.Error(id, e.Perception)
			}
		}
	}
	t.Log(weak, "of", grown, "with weak eyes,", have, "with glasses")
	if weak == have || have == 0 || weak*2 > grown {
		t.Fatal("not a few")
	}
	me := b.playerID()
	moveTo(b, me, Placement{Cell: bz.Entry})
	withTraits(b, me, func(e *SpatialEntity) {
		e.Asleep, e.WakeAt, e.Perception, e.WeakEyes, e.Money = false, 0, 3, weakEyesMiss, 100000
		e.Glasses, e.GlassesOff, e.EyesTested, e.Intellect, e.IntellectPractice = false, false, false, 5, 0
	})
	ask := func(n, body string) Result {
		moveTo(c.town, bz.Worker, Placement{Cell: bz.Entry})
		return c.Submit(me, spatialProposal(c, n, ActionEyeTest, ActionArgs{Body: body}))
	}
	if r := ask("e-1", glassesMade); r.Status == "accepted" {
		t.Fatal("glasses before a test")
	}
	if o := b.eyeTestOptions(me); len(o) != 1 || o[0].Body != "" {
		t.Fatal(o)
	}
	r := ask("e-2", "")
	t.Log(r.Message)
	if r.Status != "accepted" || !c.town.Entities[me].EyesTested || c.town.Entities[me].Perception != 3 {
		t.Fatal(r)
	}
	total := c.town.moneyTotal()
	for range eyeTestTakes {
		if c.town.Entities[me].BusyUntil < c.clock.Tick() {
			break
		}
		c.Submit(me, spatialProposal(c, fmt.Sprint("w-", c.clock.Tick()), ActionWait, ActionArgs{}))
	}
	r = ask("e-3", glassesMade)
	t.Log(r.Message)
	e := c.town.Entities[me]
	if r.Status != "accepted" || !e.Glasses || e.Perception != 3+weakEyesMiss || e.Intellect != 5+glassesBonus || e.Money >= 100000 || c.town.moneyTotal() != total {
		t.Fatal(r, e.Perception, e.Money, total, c.town.moneyTotal())
	}
	for _, at := range []struct {
		how             string
		notices, thinks int
	}{{glassesOff, e.Perception - weakEyesMiss, 5}, {glassesOn, e.Perception, 5 + glassesBonus}} { // The trade.
		r := c.Submit(me, spatialProposal(c, "wear-"+at.how, ActionWearGlasses, ActionArgs{Body: at.how}))
		if e := c.town.Entities[me]; r.Status != "accepted" || e.Perception != at.notices || e.Intellect != at.thinks {
			t.Fatal(at.how, r, e.Perception, e.Intellect)
		}
		t.Log(r.Message)
	}
	if len(c.town.eyeTestOptions(me)) != 0 {
		t.Fatal("offered twice")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}

// Townsfolk with weak eyes go there themselves, once they can pay.
func TestTownsfolkGetGlasses(t *testing.T) {
	t.Parallel()
	c, bz := opticianTown(t)
	b := c.town
	for _, id := range b.sortedActors() {
		if e := b.Entities[id]; e.WeakEyes == 0 || e.Glasses || !b.isTownsfolk(id) {
			continue
		}
		withTraits(b, id, func(e *SpatialEntity) { e.Money, e.Asleep, e.WakeAt = 1000000, false, 0 })
		b.now = tickAt(21, 11*60)
		if b.eyesErrand(id, b.now) != bz.FloorID {
			t.Fatal(id, "never goes")
		}
		moveTo(b, id, Placement{Cell: bz.Entry})
		moveTo(b, bz.Worker, Placement{Cell: bz.Entry})
		saw := b.Entities[id].Perception
		for range 2 {
			effect, ok := b.eyesTurn(id, bz.FloorID, func(p Proposal) spatialEffect {
				effect, _ := b.planEyeTest(id, p.Args.Body)
				return effect
			})
			if !ok {
				t.Fatal("did nothing there")
			}
			b.sawBetter(Event{Kind: effect.kind, ActorID: id, Payload: effect.payload}, &effect.entity)
			effect.entity.BusyUntil, effect.entity.BusyWith = 0, ""
			b.Entities[id] = effect.entity
		}
		if e := b.Entities[id]; !e.Glasses || e.Perception <= saw || b.eyesErrand(id, b.now) != "" || b.glassesLook(id) == "" {
			t.Fatal("came away without", e.Glasses, e.Perception)
		}
		return
	}
	t.Fatal("nobody to go")
}
