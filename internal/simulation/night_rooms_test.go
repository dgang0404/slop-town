// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"fmt"
	"testing"
)

func innTown(t *testing.T) (*Coordinator, *Business) {
	t.Helper()
	for seed := int64(1); seed <= 40; seed++ {
		c := townWith(t, seed, TownTown, 0, -1, nightPack())
		for i := range c.town.Businesses {
			if bz := &c.town.Businesses[i]; bz.Upstairs != nil {
				return c, bz
			}
		}
	}
	t.Fatal("no town has an inn")
	return nil, nil
}

// backFromBreak brings the inn's staff back from any break, so there's
// someone to pay whatever minute the test asks.
func backFromBreak(b *Town, bz *Business) {
	for _, id := range staffOf(bz) {
		e := b.Entities[id]
		e.Pause, e.PausedUntil = Pause{}, 0
		b.Entities[id] = e
	}
}

func standAt(b *Town, id string, at CellPosition) {
	e := b.Entities[id]
	e.Asleep, e.Seated, e.Placement = false, false, Placement{Cell: at}
	b.Entities[id] = e
}

// A room is paid for, kept until the morning, and opens the stair to its
// guests and to nobody else. The save keeps it.
func TestTakingARoom(t *testing.T) {
	c, bz := innTown(t)
	b, player := c.town, c.town.playerID()
	b.now = 18*60 - dayStartMinute
	var foot CellPosition
	for _, s := range b.Stairs {
		if s.Head.FloorID == roomsFloor(bz) {
			foot = s.Foot
		}
	}
	standAt(b, player, foot)
	standAt(b, bz.Worker, bz.Entry)
	e := b.Entities[player]
	e.Money = b.coins(500)
	b.Entities[player] = e
	if _, failure := b.move(player, e, Up); failure == nil {
		t.Fatal("went up without a room")
	}
	if _, failure := b.planRoom(player, e); failure != nil {
		t.Fatal(failure.message)
	}
	total := b.moneyTotal()
	b.tookRoom(player, &e, roomActivity, b.now)
	b.Entities[player] = e
	if at, r, ok := b.nightRoom(player); !ok || at.FloorID != bz.FloorID || r.Who != player || e.Money >= b.coins(500) || b.moneyTotal() != total {
		t.Fatal("the room wasn't let and paid for", ok, e.Money)
	}
	if _, failure := b.planRoom(player, e); failure == nil {
		t.Fatal("took a second room")
	}
	up, failure := b.move(player, e, Up)
	if failure != nil || up.entity.Placement.Cell.FloorID != roomsFloor(bz) {
		t.Fatal("a guest couldn't go up")
	}
	b.Entities[player] = up.entity
	if err := b.validBusinesses(); err != nil {
		t.Fatal(err)
	}
	if err := b.validStairs(); err != nil {
		t.Fatal(err)
	}
	// Asleep in the room's own bed, and out by way of the stair.
	for range 30 {
		effect, failure := b.sleep(player, b.Entities[player], false)
		if failure != nil {
			t.Fatal(failure.message)
		}
		if effect.kind == "actor_slept" {
			break
		}
		b.Entities[player] = effect.entity
	}
	if _, r, _ := b.nightRoom(player); !inReach(b.Entities[player].Placement.Cell, b.Entities[roomBedID(bz, r.Room)].Placement.Cell) {
		t.Fatal("not by the room's bed")
	}
	for range 40 {
		effect, failure := b.goOut(player, b.Entities[player])
		if failure != nil {
			t.Fatal(failure.message)
		}
		b.Entities[player] = effect.entity
		if effect.kind == "actor_went_out" {
			break
		}
	}
	if b.Entities[player].Placement.Cell != bz.Outside {
		t.Fatal("couldn't leave")
	}
	var kept Business
	data, err := json.Marshal(bz)
	if err != nil || json.Unmarshal(data, &kept) != nil || len(kept.Rooms) != 1 || kept.Rooms[0] != bz.Rooms[0] || len(kept.Upstairs) != len(bz.Upstairs) {
		t.Fatal("the save lost the room", err)
	}
	b.now += 24 * 60
	if _, _, ok := b.nightRoom(player); ok {
		t.Fatal("the room never came free")
	}
}

// Asking someone up has its own answer. A no is a no for the night, and a yes
// agrees to nothing but going up. A child and a relative are never asked.
func TestAskingSomeoneUp(t *testing.T) {
	c, bz := innTown(t)
	b := c.town
	var a, z string
	grown := b.closeGrown()
	for i, id := range grown {
		for _, other := range grown[i+1:] {
			if a == "" && b.closeFancy(id, other) && b.closeFancy(other, id) && !b.employedAt(bz, id) && !b.employedAt(bz, other) {
				a, z = id, other
			}
		}
	}
	if a == "" {
		t.Skip("nobody to ask in this town")
	}
	closePairOn(b, a, z)
	b.now = 18*60 - dayStartMinute
	standAt(b, a, bz.Entry)
	standAt(b, z, bz.Entry)
	standAt(b, bz.Worker, bz.Entry)
	if b.roomAskReady(a, z) {
		t.Fatal("asked up with no room")
	}
	bz.Rooms = []NightRoom{{Room: 1, Who: a, Leave: b.now + 60, Until: b.now + 600}}
	if !b.roomAskReady(a, z) || b.roomAskReady(z, a) {
		t.Fatal("only whoever has the room may ask")
	}
	for id := range b.Entities {
		if b.isChild(id) {
			standAt(b, id, bz.Entry)
			if b.roomAskReady(a, id) {
				t.Fatal("a child could be asked up")
			}
		}
	}
	related := b.Entities[z]
	parents := related.Parents
	related.Parents = []string{a, a}
	b.Entities[z] = related
	if b.roomAskReady(a, z) || b.closeReady(a, z) {
		t.Fatal("a relative could be asked up")
	}
	related.Parents = parents
	b.Entities[z] = related
	b.finishRoomAsk(a, z, false, b.now)
	if b.roomAskReady(a, z) || b.closeReady(a, z) || b.mayGoUp(z, CellPosition{FloorID: bz.FloorID}) {
		t.Fatal("a no was not a no for the night")
	}
	b.changeBond(z, a, func(r *Bond) { r.CloseNo = 0 })
	b.finishRoomAsk(a, z, true, b.now)
	if !b.mayGoUp(z, CellPosition{FloorID: bz.FloorID}) || len(b.Closes) > 0 {
		t.Fatal("a yes to going up should open the stair and nothing more")
	}
}

// People further back in the family are relatives too.
func TestRelativesFurtherBackAreLeftOut(t *testing.T) {
	b := townWith(t, 3, TownTown, 0, -1, nightPack()).town
	g := b.closeGrown()
	if len(g) < 7 {
		t.Fatal("too few grown-ups")
	}
	set := func(id string, parents ...string) {
		e := b.Entities[id]
		e.Parents = parents
		b.Entities[id] = e
	}
	for _, id := range g {
		set(id)
	}
	set(g[1], g[0], g[2])
	set(g[3], g[0], g[2])
	set(g[4], g[1], g[5])
	set(g[6], g[3], g[5])
	for _, pair := range [][2]string{{g[0], g[4]}, {g[3], g[4]}, {g[4], g[6]}, {g[1], g[3]}} {
		if b.closeAdults(pair[0], pair[1]) || b.closeAdults(pair[1], pair[0]) {
			t.Fatal("relatives were let through", pair)
		}
	}
	if !b.closeAdults(g[0], g[2]) {
		t.Fatal("two grown-ups who aren't related were refused")
	}
}

// Some of the town goes out of an evening, mostly to the same place, and a
// child never does.
func TestRegularsKeepToTheirPlace(t *testing.T) {
	out := 0
	for seed := int64(1); seed <= 8; seed++ {
		b := townWith(t, seed, TownTown, 0, -1, nightPack()).town
		for _, id := range b.closeGrown() {
			places, nights := map[string]int{}, 0
			for day := int64(1); day <= 60; day++ {
				if place, ok := b.nightPlace(id, day); ok && b.goesOut(id, day) {
					places[place]++
					nights++
				}
			}
			if nights == 0 {
				continue
			}
			out++
			most := 0
			for _, n := range places {
				most = max(most, n)
			}
			if nights == 60 || most*2 < nights {
				t.Fatal(seed, id, "keeps to no place", places)
			}
		}
	}
	if out == 0 {
		t.Fatal("nobody ever goes out")
	}
}

// A couple spend an evening at the inn. Left to themselves, over a few such
// evenings, one takes a room, asks, and they go up and then home. Nobody is
// upstairs who hasn't a room, and nobody's money is lost.
func TestACoupleTakeARoom(t *testing.T) {
	asked, up := 0, 0
	for seed := int64(1); seed <= 16 && (asked == 0 || up == 0); seed++ {
		c := townWith(t, seed, TownTown, 0, -1, nightPack())
		b := c.town
		var bz *Business
		for i := range b.Businesses {
			if b.Businesses[i].Upstairs != nil {
				bz = &b.Businesses[i]
			}
		}
		if bz == nil {
			continue
		}
		var a, z string
		grown := b.closeGrown()
		for i, id := range grown {
			for _, other := range grown[i+1:] {
				free := func(id string) bool {
					_, _, start, end, works := b.workShiftOf(id)
					return id != b.playerID() && b.isTownsfolk(id) && !(works && start < 21*60 && end > 18*60)
				}
				if a == "" && free(id) && free(other) && b.closeFancy(id, other) && b.closeFancy(other, id) {
					a, z = id, other
				}
			}
		}
		if a == "" {
			continue
		}
		wait := func() {
			r := c.Submit(b.playerID(), Proposal{Scope: c.scope, Version: 1, RequestID: fmt.Sprint("w", c.clock.Tick()), Action: ActionWait})
			if r.Status != "accepted" {
				t.Fatal(r.Message)
			}
			b = c.town
		}
		for b.ClockMinute(c.clock.Tick()) < 18*60 {
			wait()
		}
		for _, p := range [][2]string{{a, z}, {z, a}} {
			e := b.Entities[p[0]]
			e.Partner, e.Asleep, e.Seated = p[1], false, false
			e.DrawnTo, e.Affection, e.Trust = map[string]int{p[1]: maxDrawn}, map[string]int{p[1]: maxAffection}, map[string]int{p[1]: maxAffection}
			e.Placement, e.Money = Placement{Cell: bz.Entry}, b.coins(500)
			b.Entities[p[0]] = e
		}
		b.now = c.clock.Tick()
		backFromBreak(b, bz)
		e := b.Entities[a]
		b.tookRoom(a, &e, roomActivity, b.now)
		b.Entities[a] = e
		if _, _, ok := b.nightRoom(a); !ok {
			t.Fatal(seed, "no room")
		}
		for range 150 {
			wait()
			b.now = c.clock.Tick()
			for i := range b.Businesses {
				if at := &b.Businesses[i]; at.Upstairs != nil {
					for _, id := range b.peopleOn(roomsFloor(at)) {
						if _, _, ok := b.nightRoom(id); !ok && !b.employedAt(at, id) {
							t.Fatal(seed, id, "is upstairs with no room")
						}
						if id == z {
							up++
						}
					}
				}
			}
			if _, r, ok := b.nightRoom(a); ok && r.With != "" || b.Entities[z].Bonds[a].CloseNo > 0 {
				asked++
			}
		}
		if err := b.validBusinesses(); err != nil {
			t.Fatal(seed, err)
		}
		t.Logf("seed %d: answered for %d minutes, the one asked was upstairs for %d", seed, asked, up)
	}
	if asked == 0 || up == 0 {
		t.Fatal("nobody asked, or nobody went up", asked, up)
	}
}

// Played a turn at a time: the player takes a room once, pays once, and "go
// up" walks them to the stair and up it from anywhere on the floor.
func TestThePlayerTakesARoomAndGoesUp(t *testing.T) {
	c, bz := innTown(t)
	b, player, floor := c.town, c.town.playerID(), bz.FloorID
	turns := 0
	do := func(action ActionKind, args ActionArgs) Result {
		turns++
		r := c.Submit(player, Proposal{Scope: c.scope, Version: 1, RequestID: fmt.Sprint("t", turns), Action: action, Args: args})
		b = c.town
		b.now = c.clock.Tick()
		bz = b.businessOn(floor)
		return r
	}
	for b.ClockMinute(c.clock.Tick()) < 18*60 {
		do(ActionWait, ActionArgs{})
	}
	standAt(b, player, bz.Entry)
	e := b.Entities[player]
	e.Money, e.BusyWith = b.coins(100), ""
	b.Entities[player] = e
	backFromBreak(b, bz)
	if r := do(ActionMove, ActionArgs{Direction: Up}); r.Status == "accepted" {
		t.Fatal("up with no room", r.Message)
	}
	if r := do(roomActivity, ActionArgs{}); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	if _, _, ok := b.nightRoom(player); !ok || b.Entities[player].Money != b.coins(100)-b.roomPrice(bz) {
		t.Fatal("the room said to be taken wasn't", b.Entities[player].Money)
	}
	if r := do(roomActivity, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("took it twice", r.Message)
	}
	for range 30 {
		r := do(ActionMove, ActionArgs{Direction: Up})
		if r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		if b.Entities[player].Placement.Cell.FloorID == roomsFloor(bz) {
			for range 40 {
				r := do(ActionGoOut, ActionArgs{})
				if b.Entities[player].Placement.Cell == bz.Outside {
					if r.ContinueWalk {
						t.Fatal("still walking once outside")
					}
					return
				}
			}
			t.Fatal("never got out again")
		}
	}
	t.Fatal("never got upstairs")
}

// Someone who said yes to coming up still goes up if a talk has paused them.
func TestARoomGuestGoesUpEvenIfPaused(t *testing.T) {
	c, bz := innTown(t)
	b, player, floor := c.town, c.town.playerID(), bz.FloorID
	turns := 0
	do := func(action ActionKind) Result {
		turns++
		r := c.Submit(player, Proposal{Scope: c.scope, Version: 1, RequestID: fmt.Sprint("p", turns), Action: action})
		b = c.town
		b.now = c.clock.Tick()
		bz = b.businessOn(floor)
		return r
	}
	for b.ClockMinute(c.clock.Tick()) < 18*60 {
		do(ActionWait)
	}
	standAt(b, player, bz.Entry)
	e := b.Entities[player]
	e.Money, e.BusyWith = b.coins(100), ""
	b.Entities[player] = e
	backFromBreak(b, bz)
	if r := do(roomActivity); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	var guest string
	for _, id := range b.closeGrown() {
		if id != player && b.isTownsfolk(id) && b.closeAdults(player, id) {
			guest = id
			break
		}
	}
	if guest == "" {
		t.Fatal("no grown-up to come up")
	}
	standAt(b, guest, bz.Entry)
	_, r, ok := b.nightRoom(player)
	if !ok {
		t.Fatal("no room")
	}
	r.With, r.Leave = guest, b.now+120
	b.setNightRoom(bz, r)
	g := b.Entities[guest]
	g.PausedUntil = b.now + 90
	b.Entities[guest] = g
	for range 40 {
		do(ActionWait)
		if b.Entities[guest].Placement.Cell.FloorID == roomsFloor(bz) {
			return
		}
	}
	t.Fatal("the guest stayed paused instead of going up", b.Entities[guest].Placement.Cell)
}

// Someone who said yes waits at the stair until the one who asked comes up.
func TestARoomGuestWaitsAtTheStair(t *testing.T) {
	c, bz := innTown(t)
	b, player, floor := c.town, c.town.playerID(), bz.FloorID
	turns := 0
	do := func(action ActionKind, args ActionArgs) Result {
		turns++
		r := c.Submit(player, Proposal{Scope: c.scope, Version: 1, RequestID: fmt.Sprint("s", turns), Action: action, Args: args})
		b = c.town
		b.now = c.clock.Tick()
		bz = b.businessOn(floor)
		return r
	}
	for b.ClockMinute(c.clock.Tick()) < 18*60 {
		do(ActionWait, ActionArgs{})
	}
	standAt(b, player, bz.Entry)
	e := b.Entities[player]
	e.Money, e.BusyWith = b.coins(100), ""
	b.Entities[player] = e
	backFromBreak(b, bz)
	if r := do(roomActivity, ActionArgs{}); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	var guest string
	for _, id := range b.closeGrown() {
		if id != player && b.isTownsfolk(id) && b.closeAdults(player, id) {
			guest = id
			break
		}
	}
	if guest == "" {
		t.Fatal("no grown-up to come up")
	}
	standAt(b, guest, bz.Entry)
	_, r, ok := b.nightRoom(player)
	if !ok {
		t.Fatal("no room")
	}
	r.With, r.Leave = guest, b.now+120
	b.setNightRoom(bz, r)
	head, ok := b.roomsStairHead(bz)
	if !ok {
		t.Fatal("no stair to the rooms")
	}
	up := false
	for range 40 {
		do(ActionWait, ActionArgs{})
		if b.Entities[guest].Placement.Cell.FloorID == roomsFloor(bz) {
			up = true
			break
		}
	}
	if !up {
		t.Fatal("the guest never came up")
	}
	if !inReach(b.Entities[guest].Placement.Cell, head) {
		t.Fatal("the guest didn't wait at the stair", b.Entities[guest].Placement.Cell, head)
	}
	if _, r, _ := b.nightRoom(player); inReach(b.Entities[guest].Placement.Cell, b.Entities[roomBedID(bz, r.Room)].Placement.Cell) && !inReach(head, b.Entities[roomBedID(bz, r.Room)].Placement.Cell) {
		t.Fatal("the guest went to the bed before the player came up")
	}
}

// One of the street cast who said yes to coming up goes up too, even if a
// talk has paused them: the same rooms as the townsfolk.
func TestACastRoomGuestGoesUpEvenIfPaused(t *testing.T) {
	c, bz := innTown(t)
	b, player, floor := c.town, c.town.playerID(), bz.FloorID
	turns := 0
	do := func(action ActionKind) Result {
		turns++
		r := c.Submit(player, Proposal{Scope: c.scope, Version: 1, RequestID: fmt.Sprint("c", turns), Action: action})
		b = c.town
		b.now = c.clock.Tick()
		bz = b.businessOn(floor)
		return r
	}
	for b.ClockMinute(c.clock.Tick()) < 18*60 {
		do(ActionWait)
	}
	standAt(b, player, bz.Entry)
	e := b.Entities[player]
	e.Money, e.BusyWith = b.coins(100), ""
	b.Entities[player] = e
	backFromBreak(b, bz)
	if r := do(roomActivity); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	var guest string
	for _, id := range b.castIDs() {
		if id != player && b.closeAdults(player, id) && b.drinkGrown(id) {
			guest = id
			break
		}
	}
	if guest == "" {
		t.Fatal("no street cast to come up")
	}
	standAt(b, guest, bz.Entry)
	_, r, ok := b.nightRoom(player)
	if !ok {
		t.Fatal("no room")
	}
	r.With, r.Leave = guest, b.now+120
	b.setNightRoom(bz, r)
	g := b.Entities[guest]
	g.PausedUntil = b.now + 90
	b.Entities[guest] = g
	for range 40 {
		do(ActionWait)
		if b.Entities[guest].Placement.Cell.FloorID == roomsFloor(bz) {
			return
		}
	}
	t.Fatal("the street cast guest stayed instead of going up", guest, b.Entities[guest].Placement.Cell)
}
