// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestAPubDrinkLoosensALittleAndTeaDoesNot(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	player := b.playerID()
	before := b.outgoingNow(player)
	tea := SpatialEntity{Name: "pot of tea", Kind: Item, Food: true, Drink: true}
	ale := SpatialEntity{Name: "pint of ale", Kind: Item, Food: true, Drink: true}
	if looseningDrink(tea) || !looseningDrink(ale) {
		t.Fatal("only ale should loosen")
	}
	e := b.Entities[player]
	b.loosen(player, &e)
	b.Entities[player] = e
	if !b.loose(player) {
		t.Fatal("the drink did not loosen them")
	}
	want := before
	if before < maxOutgoing {
		want = before + 1
	}
	if b.outgoingNow(player) != want {
		t.Fatal("outgoing", b.outgoingNow(player), "want", want)
	}
	// A second drink renews the while and adds no further step.
	b.loosen(player, &e)
	b.Entities[player] = e
	if b.outgoingNow(player) != want {
		t.Fatal("a second drink stacked", b.outgoingNow(player))
	}
	b.now = e.LooseUntil
	if b.loose(player) || b.outgoingNow(player) != b.Entities[player].Outgoing {
		t.Fatal("the loosening lasted")
	}
}

func TestTownsfolkLoosenByTheSameDrink(t *testing.T) {
	saw := false
	for seed := int64(1); seed <= 8; seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		for id, person := range b.Entities {
			if person.Kind != Actor || id == b.playerID() || b.isChild(id) {
				continue
			}
			e := b.Entities[id]
			before := b.outgoingNow(id)
			b.loosen(id, &e)
			b.Entities[id] = e
			if !b.loose(id) {
				t.Fatal("a townsperson was not loosened", seed, id)
			}
			if before < maxOutgoing && b.outgoingNow(id) != before+1 {
				t.Fatal("outgoing", seed, id)
			}
			saw = true
			break
		}
	}
	if !saw {
		t.Fatal("no townsperson to loosen")
	}
}
