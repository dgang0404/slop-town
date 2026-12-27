// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// On dance night two people in the hall can take the floor once: it takes
// them both a few minutes, and a refusal takes nobody any time. No other
// evening has a dance, and bingo's never does.
func TestTheWeeklyDance(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, nil).town
	if b.danceWeekday() == b.bingoWeekday() {
		t.Fatal("the dance is on bingo night")
	}
	var hall *Business
	nights := 0
	for day := int64(2); day < 16; day++ {
		if bz := b.danceHall(tickAt(day, danceFrom)); bz != nil {
			hall, b.now = bz, tickAt(day, danceFrom+5)
			nights++
		}
		if b.danceHall(tickAt(day, danceFrom-1)) != nil {
			t.Error("dancing before it starts, day", day)
		}
	}
	if hall == nil || nights > 2 {
		t.Fatal("dance nights in a fortnight:", nights)
	}
	goers, there := 0, []string{}
	spot := b.Entities[b.playerID()].Placement
	for _, c := range b.Entities {
		if c.Placement.Cell.FloorID == hall.FloorID {
			spot = c.Placement
		}
	}
	spot.Cell.FloorID = hall.FloorID
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if b.Entities[id].Kind != Actor || b.isChild(id) || worksAt(hall, id) {
			continue
		}
		if b.danceGoer(id) {
			goers++
		}
		if len(there) < 40 {
			e := b.Entities[id]
			e.Placement, e.BusyWith, e.BusyUntil, e.Asleep, e.WakeAt = spot, "", 0, false, 0
			b.Entities[id] = e
			if b.mayDance(id) {
				there = append(there, id)
			}
		}
	}
	if goers == 0 || len(there) < 12 {
		t.Fatal("goers", goers, "free in the hall", len(there))
	}
	count := map[string]int{}
	for i := 0; i+1 < len(there); i += 2 {
		id, other := there[i], there[i+1]
		if !b.canDance(id, other) {
			t.Fatal(id, "can't ask", other)
		}
		effect, no := b.planDance(id, b.Entities[id], other)
		if no != nil || strings.ContainsAny(effect.message, "{}|") || effect.message == "" {
			t.Fatal(no, effect.message)
		}
		count[effect.payload.Verdict]++
		b.Entities[id] = effect.entity
		b.danced(Event{Kind: dancedKind, ActorID: id, Tick: b.now, Payload: effect.payload})
		danced := effect.payload.Verdict != "no"
		if b.residentBusy(id, b.now) != danced || b.residentBusy(other, b.now) != danced || b.Entities[id].BusyUntil != b.Entities[other].BusyUntil && danced {
			t.Error("the time a dance takes:", effect.payload.Verdict, b.Entities[id].BusyUntil, b.Entities[other].BusyUntil)
		}
		if b.canDance(id, other) || b.canDance(other, id) || !slices.Contains(b.Entities[other].DancedWith, id) {
			t.Error("asked twice in one evening")
		}
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
	t.Log("nights", nights, "goers", goers, "answers", count)
}
