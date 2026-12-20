// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func TestGardenCycle(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		moveTo(b, id, Placement{Cell: b.homeOf(id).Entry})
		do := func(move string) spatialEffect {
			old := b.Entities[id]
			effect, fail := b.gardenAction(id, move)
			if fail != nil || effect.message == "" || !reflect.DeepEqual(old, b.Entities[id]) {
				t.Fatal(move, fail)
			}
			if err := b.applySpatial(&Event{Scope: Scope{"town", "main"}, Tick: b.now, Kind: effect.kind, ActorID: id, Payload: effect.payload}, effect, c.clock); err != nil {
				t.Fatal(err)
			}
			return effect
		}
		do("sow cress")
		if _, fail := b.gardenAction(id, "pick"); fail == nil {
			t.Fatal("picked early")
		}
		weeded := false
		for limit := b.now + 3*minutesPerDay; b.now < limit; b.now++ {
			b.growAtHome(id, b.Entities[id], b.now)
			options := b.gardenOptions(id)
			if slices.Contains(options, "weed") {
				do("weed")
				weeded = true
			}
			if slices.Contains(options, "water") {
				do("water")
			}
			if slices.Contains(options, "pick") {
				break
			}
		}
		state := b.Entities[id].Garden
		data, _ := json.Marshal(state)
		var copy HomeGarden
		if json.Unmarshal(data, &copy) != nil || copy != *state || !weeded {
			t.Fatal("save or weeds")
		}
		item := do("pick").payload.ItemID
		if !b.Entities[item].Food || b.Entities[item].Placement.HolderID != id {
			t.Fatal("no harvest")
		}
		if _, fail := b.eat(id, b.Entities[id], item); fail != nil {
			t.Fatal(fail)
		}
	}
}
