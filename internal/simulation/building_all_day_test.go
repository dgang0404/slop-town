// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// A day's building stops for what it should, and says so.
func TestBuildingOnAllDay(t *testing.T) {
	t.Parallel()
	_, b, _ := buildingTown(t, 42)
	at := b.freePlots()[0]
	plan := BuildPlan{Walls: b.wallsHere()[0], Rooms: 1}
	put := func(loads, goes int) {
		cl := b.Council.clone()
		cl.Builds = []Build{{Asker: player, Door: at.door, Plan: plan, Asked: 1, Given: 1, Loads: loads, Goes: goes}}
		if goes == plan.goes() {
			cl.Builds[0].Done = 3
		}
		b.Council = cl
	}
	reset := func() {
		b.now = tickAt(3, 11*60)
		withTraits(b, player, func(e *SpatialEntity) {
			e.Placement, e.Fatigue, e.Hurt, e.BusyWith, e.BusyUntil, e.Asleep = Placement{Cell: b.outsideOf(at)}, 0, 0, "", 0, false
		})
		put(2, 3)
	}
	for _, x := range []struct {
		name string
		more bool
		says bool
		set  func()
	}{
		{"loads and light", true, false, func() {}},
		{"no loads", false, true, func() { put(0, 3) }},
		{"finished", false, false, func() { put(0, plan.goes()) }},
		{"dark", false, true, func() { b.now = tickAt(3, 23*60) }},
		{"worn out", false, true, func() { withTraits(b, player, func(e *SpatialEntity) { e.Fatigue = fatigueLimit }) }},
		{"hurt", false, false, func() { withTraits(b, player, func(e *SpatialEntity) { e.Hurt = 1 }) }},
		{"stopped half way", false, false, func() {
			withTraits(b, player, func(e *SpatialEntity) { e.BusyWith, e.BusyUntil = ActionBuild, b.now+20 })
		}},
	} {
		reset()
		x.set()
		if more, said := b.buildsOn(player, 0); more != x.more || (said != "") != x.says {
			t.Fatal(x.name, more, said)
		} else {
			t.Log(x.name, said)
		}
	}
	reset()
	if !slices.Contains(b.buildingWork(player), siteAllDay) {
		t.Fatal("not offered", b.buildingWork(player))
	}
	effect, no := b.planBuild(player, b.Entities[player], siteAllDay)
	if no != nil || effect.kind != siteWorked || effect.payload.Council.Builds[0].Loads != 1 {
		t.Fatal(effect.message, no)
	}
	b.Entities[player+"-log"] = SpatialEntity{Name: "length of timber", Kind: Item, Material: "oak", Portable: true, Placement: Placement{HolderID: player}}
	put(0, 3)
	if item := b.siteThing(player, ""); item == "" {
		t.Fatal("nothing in hand to build with")
	}
	if effect, no = b.planBuild(player, b.Entities[player], siteAllDay); no != nil || effect.payload.ItemID == "" {
		t.Fatal("didn't put in what they had", effect.message, no)
	}
	t.Log(effect.message)
}
