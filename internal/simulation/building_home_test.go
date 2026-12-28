// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A finished house is a real one: a door on the street, a home behind it, and
// somewhere to move to.
func TestMovingIntoAHouse(t *testing.T) {
	t.Parallel()
	for _, rooms := range []int{1, 4} {
		c, b, _ := buildingTown(t, 42)
		at := b.freePlots()[0]
		plan := BuildPlan{Walls: b.wallsHere()[0], Rooms: rooms}
		cl := b.Council.clone()
		cl.Builds = []Build{{Asker: player, Door: at.door, Plan: plan, Asked: 1, Given: 1, Loads: 1, Goes: plan.goes() - 1, Flaws: 5}}
		b.Council = cl
		withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.outsideOf(at)} })
		c.clock.tick = tickAt(3, 11*60)
		b.now = c.clock.tick
		wall := b.grid(at.door.FloorID) // Another copy of the town may still have this.
		for tries := 0; b.builtBy(player) == nil; tries++ {
			if tries > 30 {
				t.Fatal("never finished", b.buildOf(player))
			}
			b.now++
			effect, no := b.planBuild(player, b.Entities[player], siteAuto)
			if no != nil {
				if effect, no = b.planBuild(player, b.Entities[player], ""); no != nil {
					cl := b.Council.clone()
					cl.Builds[0].Loads = 1
					b.Council = cl
					continue
				}
			}
			b.installCouncil(effect.payload)
			if e := effect.entity; effect.kind == siteWorked {
				b.workedOnSite(Event{ActorID: player, Tick: b.now, Payload: effect.payload}, &e)
				b.Entities[player] = e
			}
		}
		if !wall[at.door.Y][at.door.X].Wall {
			t.Fatal("the doorway opened in every copy of the town")
		}
		h := b.builtBy(player)
		t.Log(h.Kind, h.Number, b.Entities[h.Door].Name, b.buildingLook(h.Door))
		if b.unlookedAfter(h.Door) {
			t.Fatal("a house just built is neglected")
		}
		if !restores(t, b, c) {
			t.Fatal("the finished house doesn't save", b.Validate())
		}
		if b.partDown(h.Door, "door") || !b.canMoveIn(player) || b.homeOf(player) == h {
			t.Fatal("not a house to move into")
		}
		old := b.homeOf(player)
		beds := len(b.onFloor(Bed, old.FloorID))
		effect, no := b.planMoveIn(player, b.Entities[player])
		if no != nil {
			t.Fatal(no)
		}
		t.Log(effect.message)
		b.Entities[player] = effect.entity
		b.moveIn(player, "")
		h = b.builtBy(player)
		if b.homeOf(player) != h || b.ownHome() != h || b.homeAt(b.Entities[player].Placement.Cell) != h || b.canMoveIn(player) {
			t.Fatal("not living there", b.homeOf(player))
		}
		if len(b.onFloor(Bed, h.FloorID)) != beds || b.larderOn(h.FloorID) == "" {
			t.Fatal("the bed and the cupboard were left behind")
		}
		if !restores(t, b, c) {
			t.Fatal("moving in doesn't save", b.Validate())
		}
		// Asleep in their own bed, and out and home again.
		if effect, no := b.sleep(player, b.Entities[player], false); no != nil {
			t.Fatal(no)
		} else {
			t.Log(effect.message)
		}
		effect, no = b.goOut(player, b.Entities[player])
		if no != nil {
			t.Fatal(no)
		}
		t.Log(effect.message)
		if effect, no = b.goHome(player, effect.entity); no != nil || effect.entity.Placement.Cell != h.Entry {
			t.Fatal("couldn't get home", no, effect.message)
		}
		t.Log(effect.message)
	}
}

// A townsperson's household moves with them, by the same rules.
func TestAHouseholdMoves(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	i := slices.IndexFunc(b.Homes, func(h Home) bool { return len(h.Members) > 2 && h.Over == "" && !b.castHome(&h) })
	if i < 0 {
		t.Fatal("no family")
	}
	family := slices.Clone(b.Homes[i].Members)
	id, floor := family[1], b.Homes[i].FloorID
	if b.isChild(id) {
		id = family[0]
	}
	at := b.freePlots()[0]
	plan := BuildPlan{Walls: b.wallsHere()[0], Rooms: 3}
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: id, Door: at.door, Plan: plan, Asked: 1, Given: 1, Goes: plan.goes(), Done: 3}}
	b.Council = cl
	b.raiseHouse(id)
	b.moveIn(id, "")
	for _, m := range family {
		if h := b.homeOf(m); h == nil || h.FloorID != id+"-built" {
			t.Fatal(m, "was left behind")
		}
	}
	old := b.homeOnFloor(floor)
	t.Log(b.Entities[old.Door].Name, "and", b.Entities[b.builtBy(id).Door].Name)
	if !old.Vacant || !strings.Contains(b.Entities[old.Door].Name, "number") && !strings.Contains(b.Entities[old.Door].Name, "door of") {
		t.Fatal("the old home isn't empty")
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
}
