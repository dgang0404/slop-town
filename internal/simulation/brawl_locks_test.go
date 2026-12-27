// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A lock's level is how hard it is and what a close look says; picking takes
// a lockpick, goes by practised hands, is quieter than force, and now and
// then costs the pick.
func TestPickingALock(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, _, other := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick()
	var home Home
	levels := map[int]int{}
	for _, h := range b.Homes {
		if h.Door == "" || h.Vacant || h.livesIn(player) {
			continue
		}
		levels[b.lockLevel(h.Door)]++
		if line := b.lockLook(player, h.Door); line == "" || b.lockLook(h.household()[0], h.Door) != "" {
			t.Fatal("a lock nobody can judge, or their own:", line)
		}
		if home.Door == "" && !h.livesIn(other) {
			home = h
		}
	}
	t.Log("levels", levels)
	if len(levels) < 2 || levels[lockLevels] > 0 {
		t.Error("homes' locks:", levels)
	}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; slices.Contains(guardedKinds, bz.Kind) && bz.Door != "" && b.lockLevel(bz.Door) < 3 {
			t.Error(bz.Kind, "has a poor lock")
		}
	}
	ready := func(fingers int) {
		withTraits(b, player, func(e *SpatialEntity) {
			e.Placement, e.Fingers, e.BrokeDay, e.Strength = Placement{Cell: home.Outside}, fingers, 0, 1
		})
	}
	ready(1)
	if _, no := b.planDoor(Observation{ObserverID: player}, b.Entities[player], home.Door, true); no == nil {
		t.Fatal("picked with nothing")
	}
	b.makeLockpick(player)
	pick := b.lockpickOf(player)
	if pick == "" {
		t.Fatal("no pick")
	}
	try := func(fingers int) (in, snapped int) {
		for range 300 {
			b.now++
			ready(fingers)
			effect, no := b.planDoor(Observation{ObserverID: player}, b.Entities[player], home.Door, true)
			if no != nil {
				t.Fatal(no)
			}
			if effect.payload.Body == breakIn {
				in++
			}
			if effect.payload.ItemID != "" {
				if snapped++; effect.payload.Body == breakIn || effect.payload.ItemID != pick {
					t.Fatal(effect.payload)
				}
			}
		}
		return in, snapped
	}
	deft, _ := try(10)
	clumsy, snaps := try(1)
	t.Log("in, of 300: deft", deft, "clumsy", clumsy, "snapped", snaps)
	if deft <= clumsy || snaps == 0 || snaps > 100 {
		t.Error(deft, clumsy, snaps)
	}
	// Seen less than a door that's forced.
	seen := map[string]int{}
	withTraits(b, other, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.WakeAt = Placement{Cell: home.Outside}, false, 0
	})
	for n := range 300 {
		for _, verdict := range []string{"", lockPicked} {
			if b.seesBreak(other, Event{Kind: "door_forced", ActorID: player, Tick: int64(n), Payload: EventPayload{Target: home.Door, Verdict: verdict, Destination: home.Outside}}) {
				seen[verdict]++
			}
		}
	}
	t.Log("seen", seen)
	if seen[lockPicked] >= seen[""] {
		t.Error("no quieter:", seen)
	}
	b.burgled(Event{Kind: "door_forced", ActorID: player, Payload: EventPayload{Target: home.Door, Body: breakHeld, HolderID: home.FloorID, ItemID: pick, Verdict: lockPicked}})
	if b.lockpickOf(player) != "" {
		t.Error("it snapped, and they've still got it")
	}
}

// The fence sells one, dearer than the locksmith; anyone else only wonders.
func TestAskingForLockpicks(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, _, other := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick()
	cell := b.Entities[player].Placement.Cell
	ask := func(crook string, money int64) (spatialEffect, *actionFailure) {
		withTraits(b, other, func(e *SpatialEntity) {
			e.Placement, e.Crook, e.Asleep, e.Hurt = Placement{Cell: cell}, crook, false, 0
		})
		withTraits(b, player, func(e *SpatialEntity) { e.Money, e.OfferedTo = money, "" })
		effect, no := b.planAskPicks(Observation{ObserverID: player}, b.Entities[player], other)
		if no == nil && strings.ContainsAny(effect.message, "{}|") {
			t.Error(effect.message)
		}
		return effect, no
	}
	if effect, no := ask("", 100000); no != nil || effect.kind != "picks_asked" {
		t.Fatal(effect.kind, no)
	}
	if _, no := ask(crookFence, 0); no == nil {
		t.Fatal("had one for nothing")
	}
	effect, no := ask(crookFence, 100000)
	if no != nil || effect.kind != "picks_bought" {
		t.Fatal(effect.kind, no)
	}
	t.Log(effect.message)
	theirs := b.Entities[other].Money
	b.askedPicks(Event{Kind: effect.kind, ActorID: player, Payload: effect.payload})
	paid := 100000 - b.Entities[player].Money
	if b.lockpickOf(player) == "" || paid <= 0 || b.Entities[other].Money != theirs+paid || paid < b.coins(picksLeast) {
		t.Fatal("paid", paid)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
