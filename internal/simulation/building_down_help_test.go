// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A friend beside you may join in pulling a building down; a stranger doesn't,
// nor whoever lives there, and it's held against whoever did.
func TestFriendsPullABuildingDown(t *testing.T) {
	t.Parallel()
	c, b, h := buildingTown(t, 42)
	b.now = tickAt(3, 11*60)
	c.clock.tick = b.now
	var folk []string
	for _, id := range b.grownTownsfolk() {
		if !h.livesIn(id) && !b.careful(id) && len(folk) < 2 {
			folk = append(folk, id)
		}
	}
	by, friend := folk[0], folk[1]
	for _, id := range append(folk, h.Owner) {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Placement, e.Asleep, e.WakeAt, e.BusyWith, e.BusyUntil, e.Warm = Placement{Cell: h.Outside}, false, 0, "", 0, maxStat
			e.AffectionFade = nil
			e.Affection = map[string]int{by: 1}
			if id == by {
				e.Affection = nil
			}
		})
	}
	hour := func() string {
		effect, no := b.planTakeDown(by, b.Entities[by], b.ruinName(h.Door))
		if no != nil {
			t.Fatal(no)
		}
		return effect.payload.Hands
	}
	for range 20 {
		b.now++
		if hands := hour(); hands != "" {
			t.Fatal("no friend, and helped", hands)
		}
	}
	for _, x := range [][2]string{{by, friend}, {friend, by}, {by, h.Owner}, {h.Owner, by}} {
		withTraits(b, x[0], func(e *SpatialEntity) {
			next := map[string]int{x[1]: shiftJokeFond}
			for k, v := range e.Affection {
				if k != x[1] {
					next[k] = v
				}
			}
			e.Affection = next
		})
	}
	joined := 0
	for range 40 {
		b.now++
		hands := hour()
		if strings.Contains(hands, h.Owner) {
			t.Fatal("helped to pull down their own home")
		}
		if hands != "" {
			joined++
		}
	}
	t.Log(joined, "hours of 40 with a friend's help")
	if joined == 0 {
		t.Fatal("a friend never helps")
	}
	effect, no := b.planTakeDown(by, b.Entities[by], b.ruinName(h.Door))
	for no == nil && effect.payload.Hands == "" {
		b.now++
		effect, no = b.planTakeDown(by, b.Entities[by], b.ruinName(h.Door))
	}
	if no != nil || effect.payload.Ruin.Goes < 1 {
		t.Fatal("their hour didn't count", no)
	}
	t.Log(effect.message)
	e := effect.entity
	b.workedOnRuin(Event{Kind: effect.kind, ActorID: by, Tick: b.now, Payload: effect.payload}, &e)
	b.Entities[by] = e
	if b.Entities[friend].BusyUntil <= b.now {
		t.Fatal("it took them no time")
	}
	for _, id := range append(folk, h.Owner) { // Made up above, so with nothing to say when they fade.
		withTraits(b, id, func(e *SpatialEntity) { e.Affection, e.AffectionFade = nil, nil })
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
}
