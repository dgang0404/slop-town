// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// A new house is felt to be without a stove, water and a drain until they're
// put in, and a reload puts none of them in by itself.
func TestFittingOutAHouse(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	for seed := int64(43); b.climate() == climateHot; seed++ { // One with a winter.
		c, b, _ = buildingTown(t, seed)
	}
	at, plan := b.freePlots()[0], BuildPlan{Walls: b.wallsHere()[0], Rooms: 1}
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: player, Door: at.door, Plan: plan, Asked: 1, Given: 1, Goes: plan.goes(), Done: 3}}
	b.Council = cl
	b.raiseHouse(player)
	b.moveIn(player, "")
	h := b.builtBy(player)
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: h.Entry} })
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick

	has := func(id string) bool { _, ok := b.Entities[id]; return ok }
	b.addComforts()
	if has(toiletID(h.FloorID)) || has(washstandID(h.FloorID)) || b.toiletHere(player) {
		t.Fatal("it came with plumbing")
	}
	if _, no := b.planWash(player, b.Entities[player], ActionWash, false); no == nil {
		t.Fatal("washed with no water")
	} else {
		t.Log(*no)
	}
	t.Log(b.fitLook(player, b.now))
	winter := int64(0)
	for day := int64(1); winter == 0; day++ {
		if d, _ := minuteClockDay(tickAt(day, 22*60)); calendarDay(d).Season == "winter" {
			winter = tickAt(day, 22*60)
		}
	}
	if !b.coldHome(player, winter) || b.coldHome(player, b.now) {
		t.Fatal("cold at the wrong time")
	}
	t.Log(b.fitLook(player, winter))
	_, cold := b.sleepTally(player, b.Entities[player], winter)

	if len(b.fitWork(player)) != 0 {
		t.Fatal("offered with nothing to make it from")
	}
	b.morningLoads(4)
	if b.buildOf(player).Loads != 1 {
		t.Fatal("the council sent nothing for it")
	}
	for _, what := range fittings {
		for tries := 0; !slices.Contains(b.buildOf(player).Fitted, what); tries++ {
			if tries > 40 {
				t.Fatal("never got the", what, "in")
			}
			b.now++
			cl := b.Council.clone()
			cl.Builds[0].Loads = 1
			b.Council = cl
			effect, no := b.planBuild(player, b.Entities[player], what)
			if no != nil {
				t.Fatal(no)
			}
			b.installCouncil(effect.payload)
			e := effect.entity
			b.workedOnSite(Event{ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
			b.Entities[player] = e
			t.Log(what, effect.message)
		}
	}
	if !has(toiletID(h.FloorID)) || !has(washstandID(h.FloorID)) || !b.toiletHere(player) || b.fitLook(player, winter) != "" || len(b.fitWork(player)) != 0 {
		t.Fatal("it's still without something", b.fitLook(player, winter))
	}
	if _, warm := b.sleepTally(player, b.Entities[player], winter); warm != cold-1 {
		t.Fatal("the stove made no odds to the night", cold, warm)
	}
	if !restores(t, b, c) {
		t.Fatal("it doesn't save", b.Validate())
	}
}

// Townsfolk in a house with no drain go out to the public one, and get there.
func TestNoDrainAtHome(t *testing.T) {
	t.Parallel()
	_, b, _ := buildingTown(t, 42)
	i := slices.IndexFunc(b.Homes, func(h Home) bool {
		return len(h.household()) == 1 && !b.isChild(h.Owner) && h.Owner != player && h.Over == "" && !h.Vacant && !b.castHome(&h)
	})
	if i < 0 {
		t.Fatal("nobody lives alone")
	}
	id := b.Homes[i].Owner
	at, plan := b.freePlots()[0], BuildPlan{Walls: b.wallsHere()[0], Rooms: 1}
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: id, Door: at.door, Plan: plan, Asked: 1, Given: 1, Goes: plan.goes(), Done: 3}}
	b.Council = cl
	b.raiseHouse(id)
	b.moveIn(id, "")
	b.now = tickAt(3, 11*60)
	withTraits(b, id, func(e *SpatialEntity) {
		e.Placement, e.Asleep, e.BusyWith, e.BusyUntil = Placement{Cell: b.builtBy(id).Entry}, false, "", 0
		e.ToiletBy, e.ToiletWorse = b.now-60, b.now-1
	})
	for steps := 0; !b.toiletHere(id); steps++ {
		effect, ok := b.toiletTurn(id, b.now)
		if !ok || steps > 400 {
			t.Fatal("stuck after", steps, b.Entities[id].Placement.Cell)
		}
		b.Entities[effect.entityID] = effect.entity
		b.now++
	}
	t.Log("there by", b.now-tickAt(3, 11*60), "minutes")
}
