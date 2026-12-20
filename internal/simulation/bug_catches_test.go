// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestBugCatchAndSave(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		e := b.Entities[id]
		key := b.Bugs[0].ID
		e.BugsFound = []string{key}
		e.Collecting = &BugCatch{Seen: key, At: e.Placement.Cell, Until: b.now}
		b.Entities[id] = e
		if _, fail := b.bugAction(id, "catch"); fail == nil {
			t.Fatal("caught without equipment")
		}
		b.Entities["jar/"+id] = SpatialEntity{Kind: Item, Name: "bug jar", Placement: Placement{HolderID: id}}
		var caught SpatialEntity
		missed := false
		for i := 0; i < 100; i++ {
			b.now++
			e.Collecting.Until = b.now
			effect, fail := b.bugAction(id, "catch")
			if fail != nil || effect.message == "" {
				t.Fatal(fail)
			}
			if effect.entity.Collecting.Caught == key {
				caught = effect.entity
			} else {
				missed = true
			}
			if b.Entities[id].Collecting.Seen != key {
				t.Fatal("planning changed the sighting")
			}
		}
		if !missed || caught.Collecting == nil {
			t.Fatal("expected hits and misses")
		}
		b.Entities[id] = caught
		hold, fail := b.bugAction(id, "keep for a while")
		if fail != nil || !hold.entity.Collecting.InJar {
			t.Fatal("jar", fail)
		}
		b.Entities[id] = hold.entity
		release, fail := b.bugAction(id, "let go")
		if fail != nil || release.entity.Collecting.Caught != "" {
			t.Fatal("release")
		}
		if b.homeAt(e.Placement.Cell) != b.homeOf(id) {
			moveTo(b, id, Placement{Cell: b.homeOf(id).Entry})
		}
		saved, fail := b.bugAction(id, "keep for good")
		if fail != nil {
			t.Fatal(fail)
		}
		data, err := json.Marshal(saved.entity)
		if err != nil {
			t.Fatal(err)
		}
		var restored SpatialEntity
		if err = json.Unmarshal(data, &restored); err != nil || !slices.Contains(restored.Collecting.Collection, key) {
			t.Fatal(err)
		}
		b.Entities[id] = restored
		if b.validBugs() != nil {
			t.Fatal(b.validBugs())
		}
	}
}
