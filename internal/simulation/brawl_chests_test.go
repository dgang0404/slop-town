// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A few places have a chest, found by turning the place over. It's forced
// loudly or picked quietly, once it's open there's nothing more in it, and
// what's in it comes from whoever it belongs to.
func TestLockedChests(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, submit, other := brawlTown(t)
	b := c.town
	b.now = c.clock.Tick()
	homes, with := 0, []Home{}
	for _, h := range b.Homes {
		if h.Door == "" || h.Vacant || h.livesIn(player) || h.livesIn(other) {
			continue
		}
		homes++
		if b.chestIn(h.FloorID) {
			with = append(with, h)
		}
	}
	t.Log("chests in", len(with), "of", homes, "homes")
	if len(with) == 0 || len(with)*2 > homes {
		t.Fatal("not a few")
	}
	home := with[0]
	for _, id := range home.household() {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Placement, e.Money = Placement{Cell: b.Entities[other].Placement.Cell}, 500000
		})
	}
	ready := func(b *Town, finds int) {
		withTraits(b, player, func(e *SpatialEntity) {
			e.Placement, e.BrokeIn, e.Finds, e.Strength, e.Coordination, e.Fingers = Placement{Cell: home.Entry}, home.FloorID, finds, 10, 10, 10
		})
	}
	ready(b, 0)
	if _, no := b.planChest(player, b.Entities[player], chestForce); no == nil {
		t.Fatal("opened before it was found")
	}
	ready(b, mostFinds)
	if _, no := b.planChest(player, b.Entities[player], chestPick); no == nil {
		t.Fatal("picked with nothing")
	}
	b.makeLockpick(player)
	opened, snapped := map[string]int{}, 0
	for range 300 {
		for _, how := range []string{chestForce, chestPick} {
			b.now++
			ready(b, mostFinds)
			effect, no := b.planChest(player, b.Entities[player], how)
			if no != nil {
				t.Fatal(no)
			}
			if strings.ContainsAny(effect.message, "{}|") {
				t.Fatal(effect.message)
			}
			if effect.payload.Body == breakIn {
				opened[how]++
			}
			if effect.payload.ItemID != "" {
				snapped++
			}
		}
	}
	t.Log("opened, of 300:", opened, "snapped", snapped, "lock", b.chestLock(home.FloorID))
	if opened[chestForce] == 0 || opened[chestPick] == 0 || opened[chestForce] == 300 || snapped == 0 {
		t.Fatal(opened, snapped)
	}
	// Heard from the street when it's forced, and not when it's picked.
	heard := 0
	withTraits(b, other, func(e *SpatialEntity) { e.Placement, e.Asleep = Placement{Cell: home.Outside}, false })
	for n := range int64(200) {
		if b.hearsForcing(other, Event{Kind: chestTried, ActorID: player, Tick: n, Payload: EventPayload{Destination: home.Outside}}) {
			heard++
		}
	}
	if heard == 0 || heard == 200 {
		t.Fatal("heard", heard)
	}
	// Played: until it opens, and then no more.
	b.now = 0
	b.Burglaries = append(b.Burglaries, Burglary{Floor: home.FloorID, Thief: player, Tick: c.clock.Tick()})
	ready(b, mostFinds)
	total := func() (n int64) {
		for _, e := range c.town.Entities {
			if e.Kind == Actor {
				n += e.Money
			}
		}
		return n
	}
	before, had := total(), c.town.Entities[player].Money
	for range 80 {
		ready(c.town, mostFinds)
		r := submit(ActionOpenChest, ActionArgs{Body: chestForce})
		if r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		if c.town.Entities[player].Finds == chestOpened {
			t.Log(r.Message)
			break
		}
	}
	g := c.town.Burglaries[len(c.town.Burglaries)-1]
	if took := c.town.Entities[player].Money - had; took != g.Money || took == 0 && g.Thing == "" || total() != before {
		t.Fatal("took", took, g, "all money", before, total())
	}
	if g.Thing != "" && c.town.carriesHot(player) == "" {
		t.Fatal("no", g.Thing)
	}
	if r := submit(ActionOpenChest, ActionArgs{Body: chestForce}); r.Status == "accepted" {
		t.Fatal("opened twice")
	}
	if !restores(t, c.town, c) {
		t.Fatal(c.town.Validate())
	}
}

// The bank always has one, under a better lock.
func TestTheBanksChest(t *testing.T) {
	t.Parallel()
	b := townWith(t, 7, TownLarge, 0, -1, brawlPack(t)).town
	shops, with := 0, 0
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if b.notShop(bz) {
			continue
		}
		shops++
		if b.chestIn(bz.FloorID) {
			with++
		}
		if bz.Kind == bankKind && (!b.chestIn(bz.FloorID) || b.chestLock(bz.FloorID) < flimsyLock+strongLock) {
			t.Error("the bank's chest", b.chestLock(bz.FloorID))
		}
	}
	t.Log("chests in", with, "of", shops, "shops")
	if with == 0 || with*3 > shops*2 {
		t.Error("not a few")
	}
}
