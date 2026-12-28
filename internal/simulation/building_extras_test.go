// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A shed, a porch and a wall go up at somebody's own door, an hour at a time,
// and each does what it's for.
func TestAShedAPorchAndAWall(t *testing.T) {
	t.Parallel()
	c, b, lived := buildingTown(t, 42)
	id := lived.Owner
	if b.homeOf(id).Over != "" || b.shedSpot(b.homeOf(id)) == nil {
		t.Fatal("not a home to add to")
	}
	at := func(cell CellPosition) {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Placement, e.Asleep, e.WakeAt, e.Seated, e.BusyWith, e.BusyUntil = Placement{Cell: cell}, false, 0, false, "", 0
			e.Coordination, e.Strength = maxStat, maxStat
		})
	}
	b.now = tickAt(3, 10*60)
	at(lived.Entry)
	if len(b.extraWork(id)) != 0 {
		t.Fatal("from indoors")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: lived.Outside} })
	if slices.Contains(b.extraWork(player), extraShed) {
		t.Fatal("at somebody else's door")
	}
	lock := b.lockOf(lived.Door)
	do := func(what string) {
		t.Helper()
		at(lived.Outside)
		effect, no := b.planBuild(id, b.Entities[id], what)
		if no != nil {
			t.Fatal(what, no)
		}
		e := effect.entity
		b.workedOnExtra(Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload}, &e)
		b.Entities[id] = e
	}
	day := int64(3)
	for _, k := range extraKinds {
		if k.id == extraRoom || k.id == extraCellar {
			continue // building_room_test.go, building_inside_test.go
		}
		do(k.id)
		if b.Extras[lived.Door].Doing != k.id {
			t.Fatal(k.id, "isn't begun")
		}
		if _, no := b.planBuild(id, b.Entities[id], k.id); no == nil {
			t.Fatal("built of nothing")
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		for !b.hasExtra(lived.Door, k.id) {
			if day++; day > 90 {
				t.Fatal("never finished", b.Extras[lived.Door])
			}
			b.now = tickAt(day, 0)
			b.extraRounds(day)
			b.now = tickAt(day, 10*60)
			do(k.id)
		}
	}
	t.Log("by day", day, b.buildingLook(lived.Door))
	if look := b.buildingLook(lived.Door); !strings.Contains(look, "shed") || !strings.Contains(look, "porch") || !strings.Contains(look, "wall") {
		t.Fatal(look)
	}
	if b.lockOf(lived.Door) != lock+wallHolds {
		t.Fatal("the wall's no trouble to a burglar")
	}

	// The shed keeps things, hides anybody, and is a bench for its own people.
	shed := b.Entities[shedID(lived.Door)]
	if shed.Kind != Container || !shed.ProvidesCover || shed.Placement.Cell == lived.Outside || !b.outdoors(shed.Placement.Cell) {
		t.Fatal("no shed", shed)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: lived.Outside} })
	if !b.canHideBehind(b.Entities[player], shedID(lived.Door)) {
		t.Fatal("nobody could hide there")
	}
	at(lived.Outside)
	r := b.recipeFor("length of timber")
	if here, open := b.makesAt(id, r); !here || !open {
		t.Fatal("can't work at their own shed")
	}
	if here, _ := b.makesAt(player, r); here {
		t.Fatal("anybody can work at it")
	}

	// Behind the wall, they're seen from close by and not from further off.
	sees := func(far int) bool {
		for _, d := range []Direction{West, East, North, South} {
			cell, ok := lived.Outside, true
			for range far {
				if cell, ok = cell.neighbor(d); !ok || !b.isFloorCell(cell) || !b.passableCell(cell) {
					ok = false
					break
				}
			}
			if ok {
				withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: cell} })
				view, err := b.sightOf(Scope{WorldID: b.WorldID, TimelineID: "main"}, player)
				if err != nil {
					t.Fatal(err)
				}
				return view.hasTarget(id)
			}
		}
		t.Fatal("nowhere to look from")
		return false
	}
	if !sees(1) || sees(4) {
		t.Fatal("the wall hides them close to, or not from afar", sees(1), sees(4))
	}
	walled := b.Extras
	b.Extras = nil
	open := sees(4)
	b.Extras = walled
	if !open {
		t.Fatal("they couldn't be seen from there without a wall either")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, b, c) {
		t.Fatal("the save lost it")
	}
}

// Townsfolk begin their own and see to them.
func TestTownsfolkAddToTheirHomes(t *testing.T) {
	t.Parallel()
	_, b, _ := buildingTown(t, 42)
	day := int64(2)
	for ; day < 90 && len(b.Extras) == 0; day++ {
		b.now = tickAt(day, 0)
		b.extraRounds(day)
	}
	if len(b.Extras) != 1 {
		t.Fatal("nobody began anything", b.Extras)
	}
	var h *Home
	for door := range b.Extras {
		h, _ = b.homeBehind(door)
	}
	id := h.Owner
	b.now = tickAt(day, 0)
	b.extraRounds(day)
	for ; !b.freeToBuild(id, tickAt(day, 11*60)); day++ {
	}
	b.now = tickAt(day, 11*60)
	withTraits(b, id, func(e *SpatialEntity) { e.Placement, e.Asleep, e.WakeAt = Placement{Cell: h.Entry}, false, 0 })
	var did []ActionKind
	act := func(p Proposal) spatialEffect { did = append(did, p.Action); return spatialEffect{kind: "did"} }
	_, out := b.extraTurn(id, b.now, act)
	withTraits(b, id, func(e *SpatialEntity) { e.Placement = Placement{Cell: h.Outside} })
	_, built := b.extraTurn(id, b.now, act)
	t.Log(id, "day", day, b.Extras, did)
	if !out || !built || !slices.Equal(did, []ActionKind{ActionGoOut, ActionBuild}) {
		t.Fatal("they didn't go out and build it")
	}
}
