// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestPetCare(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if len(b.Pets) == 0 {
		t.Fatal("no pets")
	}
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		moveTo(b, id, Placement{Cell: b.homeOf(id).Entry})
		p := b.newPet(id, "dog", id)
		b.Pets = []Pet{p}
		b.now = p.Fed + minutesPerDay
		b.Entities["supply"] = SpatialEntity{Kind: Item, Name: "pet food pouch", Placement: Placement{HolderID: id}}
		for _, move := range []string{"feed", "make bed", "walk", "settle"} {
			before := b.Pets[0]
			effect, fail := b.petAction(id, move+" "+strings.ToLower(p.Name))
			if fail != nil || effect.message == "" || before != b.Pets[0] {
				t.Fatal(move, fail, effect.message)
			}
			b.applyPet(Event{ActorID: id, Payload: effect.payload, Tick: b.now})
		}
		if b.Pets[0].Feeder != id || !b.Entities["supply"].Gone || b.Pets[0].Walked == 0 {
			t.Fatal("care not remembered")
		}
		data, _ := json.Marshal(b.Pets)
		var copy []Pet
		if json.Unmarshal(data, &copy) != nil || !reflect.DeepEqual(copy, b.Pets) || b.validPets() != nil {
			t.Fatal("save")
		}
	}
}

func TestPetMissingAndRefusal(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	owner, finder := b.TownsfolkID(1), b.playerID()
	at := b.homeOf(owner).Outside
	moveTo(b, finder, Placement{Cell: at})
	p := b.newPet("missing", "dog", owner)
	p.At, p.Lost = at, 1
	b.Pets = []Pet{p}
	act := func(move string) string {
		e, fail := b.petAction(finder, move+" "+strings.ToLower(p.Name))
		if fail != nil {
			t.Fatal(move, fail)
		}
		b.applyPet(Event{ActorID: finder, Payload: e.payload, Tick: b.now})
		return e.payload.Body
	}
	act("report")
	if !b.Pets[0].Reported || b.Pets[0].At != at {
		t.Fatal("changed location by reporting")
	}
	p.Finder = finder
	b.Pets[0] = p
	if act("bring home") != "pet-reunite" || b.Pets[0].Lost != 0 {
		t.Fatal("missing")
	}
	withTraits(b, owner, func(e *SpatialEntity) { e.Asleep = false })
	moveTo(b, finder, Placement{Cell: b.homeOf(owner).Entry})
	moveTo(b, owner, Placement{Cell: b.homeOf(owner).Entry})
	p.Lost, p.Finder, p.Young, p.Listed = 0, "", true, true
	b.Pets[0] = p
	act("decline")
	b.Pets[0].refuse(owner)
	if _, fail := b.petAction(finder, "adopt "+strings.ToLower(p.Name)); fail == nil {
		t.Fatal("forgot refusal")
	}
}
