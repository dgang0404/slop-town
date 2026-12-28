// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Hammering while the street's asleep wakes some of it, who sleep the worse for
// it and mind; by day it wakes nobody.
func TestBuildingIsHeard(t *testing.T) {
	t.Parallel()
	c, b, h := buildingTown(t, 42)
	b.now = tickAt(3, 6*60+30)
	c.clock.tick = b.now
	near := func(id string) bool {
		o := b.homeOf(id)
		return o != nil && o.Door != h.Door && o.Outside.FloorID == h.Outside.FloorID && manhattanDistance(o.Outside, h.Outside) <= hammerCarries
	}
	slept := 0
	for _, id := range b.sortedActors() {
		o := b.homeOf(id)
		if o == nil || id == h.Owner {
			continue
		}
		withTraits(b, id, func(e *SpatialEntity) {
			e.Placement, e.Asleep, e.WakeAt = Placement{Cell: o.Entry}, true, b.now+60
		})
		if near(id) {
			slept++
		}
	}
	builder := h.Owner
	withTraits(b, builder, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.WakeAt = Placement{Cell: h.Outside}, false, 0
	})
	effect := spatialEffect{kind: siteWorked, entityID: builder, entity: b.Entities[builder]}
	if got := b.hammering(builder, effect); len(got.payload.Woken) != 0 {
		t.Fatal("marking it out woke somebody")
	}
	effect.entity.BusyUntil = b.now + 50
	woke, times := map[string]bool{}, 0
	for range 12 {
		b.now++
		got := b.hammering(builder, effect)
		for _, who := range strings.Fields(got.payload.Woken) {
			if !near(who) {
				t.Fatal("heard too far off by", who)
			}
			woke[who] = true
		}
		if len(got.payload.Woken) > 0 {
			if times++; times < 4 {
				t.Log(got.message)
			}
			if got.message == "" {
				t.Fatal("nobody said so")
			}
		}
	}
	t.Log(slept, "asleep near by, and", len(woke), "woken over twelve hours")
	if slept == 0 || len(woke) == 0 {
		t.Fatal("nobody near was woken")
	}
	var who string
	for id := range woke {
		if who == "" || id < who {
			who = id
		}
	}
	e := b.Entities[who]
	_, before := b.sleepTally(who, e, b.now)
	b.woken(Event{ActorID: builder, Tick: b.now, Payload: EventPayload{Woken: who}})
	if _, after := b.sleepTally(who, b.Entities[who], b.now); after <= before {
		t.Fatal("slept as well as ever", before, after)
	}
	for id := range b.Entities {
		if e := b.Entities[id]; e.Asleep {
			e.Asleep, e.WakeAt = false, 0
			b.Entities[id] = e
		}
	}
	if got := b.hammering(builder, effect); len(got.payload.Woken) != 0 {
		t.Fatal("woke somebody who's up")
	}
}
