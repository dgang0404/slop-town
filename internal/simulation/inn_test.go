// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func townWithInn(t *testing.T, seed int64) (*Coordinator, *Business) {
	t.Helper()
	c := townWith(t, seed, TownLarge, 0, -1, nil)
	bz := c.town.townInn()
	if bz == nil {
		t.Fatal("a big town with no inn")
	}
	return c, bz
}

// The player takes a room, goes up to it, sleeps, and has breakfast; nobody
// without a room goes up, and a room is only shared by two who want to.
func TestARoomAtTheInn(t *testing.T) {
	t.Parallel()
	c, bz := townWithInn(t, 7)
	b := c.town
	me := b.playerID()
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if !b.hasTable(bz.FloorID) || len(bz.Upstairs) == 0 {
		t.Fatal("no table, or no rooms")
	}
	var foot CellPosition
	for _, s := range b.Stairs {
		if s.Foot.FloorID == bz.FloorID {
			foot = s.Foot
		}
	}
	if foot.FloorID == "" {
		t.Fatal("no stair")
	}
	b.now = tickAt(2, 21*60)
	withTraits(b, me, func(e *SpatialEntity) { e.Placement, e.Money = Placement{Cell: foot}, 0 })
	if len(b.innRoomOptions(me)) != 0 || b.mayGoUp(me, foot) {
		t.Error("a room for nothing")
	}
	withTraits(b, me, func(e *SpatialEntity) { e.Money = 100000 })
	lines := strings.Join(b.innLines(me, bz, b.now), "\n")
	if t.Log(lines); lines == "" || strings.ContainsAny(lines, "{}|") {
		t.Error("the inn says nothing of itself")
	}
	effect, failure := b.planInnRoom(me, "")
	if failure != nil {
		t.Fatal(failure)
	}
	t.Log(effect.message)
	event := Event{Kind: innRoomLet, ActorID: me, Tick: b.now, Sequence: 1, Payload: effect.payload}
	e := effect.entity
	b.innLet(event, &e)
	b.Entities[me] = e
	price := int64(effect.payload.Value)
	if e.Money != 100000-price || price < 1 || !b.mayGoUp(me, foot) || len(b.innRoomOptions(me)) != 0 {
		t.Error("the room isn't theirs", e.Money, price)
	}
	_, r, _ := b.nightRoom(me)
	bed := b.Entities[roomBedID(bz, r.Room)].Placement.Cell
	if _, _, ok := b.routeStep(foot, func(at CellPosition) bool { return inReach(at, bed) }); !ok {
		t.Error("no way up to bed")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	withTraits(b, me, func(e *SpatialEntity) { e.Placement, e.Hungry, e.AteBy = Placement{Cell: bed}, true, 0 })
	slept, failure := b.sleep(me, b.Entities[me], false)
	if failure != nil || !slept.entity.Asleep {
		t.Fatal("couldn't sleep there", failure)
	}
	b.now = tickAt(3, 7*60)
	e = slept.entity
	e.Asleep = false
	b.woke(me, &e, b.now)
	if t.Log(b.wakeWords(e) + b.innWaking(e)); e.Hungry || b.innWaking(e) == "" {
		t.Error("no breakfast")
	}
	b.now = tickAt(3, 12*60)
	if _, _, has := b.nightRoom(me); has {
		t.Error("the room is theirs for good")
	}
}

// Only two people who are together share a room, and only when both want to.
func TestSharingARoomAtTheInn(t *testing.T) {
	t.Parallel()
	c, bz := townWithInn(t, 7)
	b := c.town
	me, other := b.playerID(), ""
	for _, id := range b.sortedActors() {
		if b.isTownsfolk(id) && !b.isChild(id) && other == "" {
			other = id
		}
	}
	b.now = tickAt(2, 20*60)
	for _, id := range []string{me, other} {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Placement, e.Money, e.Partner, e.Asleep = Placement{Cell: bz.Entry}, 100000, "", false
		})
	}
	if _, failure := b.planInnRoom(me, other); failure == nil {
		t.Error("a room shared with somebody they aren't with")
	}
	withTraits(b, me, func(e *SpatialEntity) { e.Partner = other })
	yes, no := 0, 0
	for _, liked := range []int{0, 8} {
		withTraits(b, other, func(e *SpatialEntity) { e.Partner, e.Affection = me, map[string]int{me: liked} })
		for day := int64(2); day < 40; day++ {
			b.now = tickAt(day, 20*60)
			effect, failure := b.planInnRoom(me, other)
			switch {
			case failure != nil:
				t.Fatal(failure)
			case effect.kind == innRoomLet && liked == 0:
				t.Fatal("a yes from somebody who doesn't care for them")
			case effect.kind == innRoomLet:
				yes++
			case liked > 0:
				no++
			}
			if strings.ContainsAny(effect.message, "{}|") {
				t.Error(effect.message)
			}
		}
	}
	if t.Log("yes", yes, "no", no); yes == 0 || no == 0 {
		t.Error("always the same answer")
	}
}

// Over a season of nights: the lodgers every night, and others now and then,
// each for a reason that's theirs; never the player, a child or its keeper.
func TestWhoSleepsAtTheInn(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{7, 9} {
		c, bz := townWithInn(t, seed)
		b := c.town
		why := map[string]int{}
		lodgers := b.lodgers()
		for day := int64(1); day <= 28; day++ {
			for _, id := range b.sortedActors() {
				reason := b.innReason(id, day)
				if reason == "" {
					continue
				}
				if why[reason]++; id == b.playerID() || b.isChild(id) || b.employedAt(bz, id) || (reason == innLodger) != slices.Contains(lodgers, id) {
					t.Fatal(seed, id, reason)
				}
			}
		}
		t.Log(seed, "lodgers", len(lodgers), "nights", why)
		if len(lodgers) < 1 || len(lodgers) > 2 || why[innLodger] != 28*len(lodgers) || len(why) < 2 {
			t.Error(seed, "lodgers", lodgers, why)
		}
	}
}

// A night of a town left to itself: the lodgers go up to their rooms, sleep
// and have breakfast, and the town still loads.
func TestNightsAtTheInn(t *testing.T) {
	t.Parallel()
	c, _ := townWithInn(t, 7)
	b := c.town
	lodgers := b.lodgers()
	slept, fed := map[string]bool{}, map[string]bool{}
	c.clock.tick, b.now = tickAt(2, 21*60), tickAt(2, 21*60)
	for n := 0; c.clock.Tick() < tickAt(3, 8*60+30); n++ {
		if r := c.Submit(b.playerID(), spatialProposal(c, "n-"+strconv.Itoa(n), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		for _, id := range lodgers {
			e := c.town.Entities[id]
			if up := c.town.innUpstairs(e.Placement.Cell) != nil; up && e.Asleep {
				slept[id] = true
			} else if up && e.AteBy == e.WokeAt+1 {
				fed[id] = true
			}
		}
	}
	b = c.town
	t.Log("lodgers", len(lodgers), "slept there", len(slept), "had breakfast", len(fed), "at", b.ClockMinute(b.now), "day", townDay(b.now))
	if len(slept) != len(lodgers) || len(fed) == 0 {
		t.Error("a lodger never came home to the inn")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
