// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A house as high as the era builds: every floor's there, joined by stairs, and
// can be walked to, saved and pulled down. One higher is refused.
func TestATallHouse(t *testing.T) {
	t.Parallel()
	for _, rooms := range []int{1, 4} {
		c, b, _ := buildingTown(t, 42)
		c.clock.tick = tickAt(3, 11*60)
		b.now = c.clock.tick
		at := b.freePlots()[0]
		set := func(plan BuildPlan, goes int, done int64) {
			cl := b.Council.clone()
			cl.Builds = []Build{{Asker: player, Door: at.door, Plan: plan, Asked: 1, Given: 1, Goes: goes, Done: done}}
			b.Council = cl
		}
		plan := BuildPlan{Walls: b.wallsHere()[0], Rooms: rooms}
		set(plan, 0, 0)
		most := b.highestHouse()
		if n := eraFloors[eraFuture]; most < 2 || most > n.most {
			t.Fatal("houses go to", most)
		}
		for plan.floors() < most {
			effect, no := b.planPlot(player, "plan taller")
			if no != nil {
				t.Fatal(no)
			}
			t.Log(effect.message)
			b.installCouncil(effect.payload)
			if next := b.buildOf(player).Plan; next.goes() != plan.goes()+floorGoes || next.floors() != plan.floors()+1 {
				t.Fatal(next, "after", plan)
			} else {
				plan = next
			}
		}
		if _, no := b.planPlot(player, "plan taller"); no == nil || slices.Contains(b.buildOptions(player), "plan taller") {
			t.Fatal("higher than anybody builds here")
		} else {
			t.Log(no.message)
		}
		for range mostRoom - rooms { // A bigger house has an upstairs of its own.
			if effect, no := b.planPlot(player, "plan bigger"); no != nil {
				t.Fatal(no)
			} else if b.installCouncil(effect.payload); b.buildOf(player).Plan.floors() > most {
				t.Fatal("made bigger, it's too high", b.buildOf(player).Plan)
			}
		}
		if x := (&Build{Plan: plan, Goes: plan.goes() - 1}); x.highUp("roof") != -plan.Taller || x.highUp("ground") != 0 {
			t.Fatal("no harder high up")
		}
		set(plan, plan.goes(), 3)
		b.raiseHouse(player)
		h := b.builtBy(player)
		if h == nil || len(h.Above) != plan.Taller {
			t.Fatal("not as planned", h)
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		if !restores(t, b, c) {
			t.Fatal("it doesn't save")
		}
		if plan.Taller == 0 {
			continue
		}
		if look := b.tallLook(h.Door); !strings.Contains(look, numberWords(plan.floors())) {
			t.Fatal(look)
		}
		top := aboveID(h, plan.Taller-1)
		from := h.Entry
		for steps := 0; from.FloorID != top; steps++ {
			next, _, ok := b.routeStep(from, func(c CellPosition) bool { return c.FloorID == top })
			if !ok || steps > 60 {
				t.Fatal("no way up from", from)
			}
			from = next
		}
		if b.homeAt(from) == nil || b.homeAt(from).Door != h.Door {
			t.Fatal("the top floor's somebody else's")
		}
		withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: from} })
		if _, err := c.Scene(player); err != nil {
			t.Fatal(err)
		}
		homes, _ := b.ruinPlace(h.Door)
		b.keepRuin(h.Door, &Ruin{By: player, Need: 12, Goes: 12, Last: 3, Down: 3})
		b.comeDown(homes, nil, player)
		if b.Entities[player].Placement.Cell != h.Outside {
			t.Fatal("left up in the air", b.Entities[player].Placement)
		}
	}
}
