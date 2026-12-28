// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// A room is asked for at the hall, voted on, built at the door, and opens off
// the end of the home with nothing in it.
func TestAnExtraRoom(t *testing.T) {
	t.Parallel()
	for _, want := range []struct{ kind, room string }{{apartmentHome, roomWorkshop}, {houseHome, roomBedroom}} {
		c, b, _ := buildingTown(t, 42)
		i := slices.IndexFunc(b.Homes, func(h Home) bool {
			return h.Kind == want.kind && b.takesRoom(&h) && b.isTownsfolk(h.Owner) && !b.isChild(h.Owner) && !b.castHome(&h)
		})
		if i < 0 {
			t.Fatal("no", want.kind)
		}
		h := b.Homes[i]
		id, hall := h.Owner, b.hall()
		b.now = tickAt(3, 12*60)
		at := func(cell CellPosition) {
			withTraits(b, id, func(e *SpatialEntity) {
				e.Placement, e.Asleep, e.WakeAt, e.Seated, e.BusyWith, e.BusyUntil, e.Coordination = Placement{Cell: cell}, false, 0, false, "", 0, maxStat
			})
		}
		at(h.Outside)
		if _, no := b.planExtra(id, b.Entities[id], extraRoom); no == nil {
			t.Fatal("built without asking")
		}
		if _, no := b.planCouncil(id, "room "+want.room); no == nil {
			t.Fatal("asked from the street")
		}
		at(hall.Entry)
		if len(b.roomOptions(id)) != len(roomKinds) {
			t.Fatal("offered", b.roomOptions(id), b.openAt(hall, b.now))
		}
		effect, no := b.planCouncil(id, "room "+want.room)
		if no != nil {
			t.Fatal(no)
		}
		b.installCouncil(effect.payload)
		m, ok := b.roomMatter()
		if !ok || m.Subject != id || len(b.roomOptions(id)) != 0 {
			t.Fatal("not on the list", m)
		}
		t.Log(b.roomMatterWords(id), "/", b.roomVoted(id, true), "/", b.roomVoted(id, false))
		// Told no, they can ask again another day.
		cl := b.Council.clone()
		b.roomDecided(cl, id, false, 3)
		b.Council = cl
		if len(b.roomOptions(id)) != 0 {
			t.Fatal("asks again the same day")
		}
		b.now = tickAt(4, 12*60)
		effect, no = b.planCouncil(id, "room "+want.room)
		if no != nil {
			t.Fatal(no)
		}
		b.installCouncil(effect.payload)
		cl = b.Council.clone()
		b.roomDecided(cl, id, true, 4)
		b.Council = cl
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		before := len(h.Cells)
		for day := int64(5); !b.hasExtra(h.Door, extraRoom); day++ {
			if day > 60 {
				t.Fatal("never built", b.Extras)
			}
			b.now = tickAt(day, 0)
			b.extraRounds(day)
			b.now = tickAt(day, 10*60)
			at(h.Outside)
			effect, no := b.planBuild(id, b.Entities[id], extraRoom)
			if no != nil {
				t.Fatal(no)
			}
			e := effect.entity
			b.workedOnExtra(Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload}, &e)
			b.Entities[id] = e
		}
		h = *b.homeOf(id)
		t.Log(want.kind, before, "rows then", len(h.Cells), h.Room, b.buildingLook(h.Door))
		if h.Room != want.room || len(h.Cells) <= before {
			t.Fatal("no room")
		}
		if err := b.validHomeLayout(&h); err != nil {
			t.Fatal("can't be walked to:", err)
		}
		in := CellPosition{FloorID: h.FloorID, X: 1, Y: len(h.Cells) - 2}
		at(in)
		for ref, e := range b.Entities {
			if ref != id && e.Kind != Actor && e.Placement.HolderID == "" && h.inRoom(e.Placement.Cell) {
				t.Fatal("it isn't empty:", e.Name)
			}
		}
		if place := b.homePlace(in); (place == InBedroom) != (want.room == roomBedroom) {
			t.Fatal("reads as", place)
		}
		b.homePlace(CellPosition{FloorID: h.FloorID, X: 1, Y: len(h.Cells) - roomRows - 1}) // The doorway.
		here, open := b.makesAt(id, b.recipeFor("length of timber"))
		if (here && open) != (want.room == roomWorkshop) {
			t.Fatal("a bench in the", want.room, here, open)
		}
		if _, err := b.Observe(Scope{WorldID: b.WorldID, TimelineID: "main"}, id); err != nil {
			t.Fatal(err)
		} else {
			t.Log(b.roomLook(in))
		}
		at(h.Outside)
		if len(b.extraWork(id)) > 0 && slices.Contains(b.extraWork(id), extraRoom) || b.takesRoom(b.homeOf(id)) {
			t.Fatal("a second room")
		}
		if err := b.Validate(); err != nil {
			t.Fatal(err)
		}
		if !restores(t, b, c) {
			t.Fatal("the save lost it")
		}
	}
}
