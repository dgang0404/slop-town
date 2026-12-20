// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"reflect"
	"testing"
)

func TestWildlife(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	if !restores(t, b, c) {
		t.Fatal("save")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	again, err := RestoreTown(data, "town", c.clock)
	if err != nil || !reflect.DeepEqual(b.wildResidents(), again.wildResidents()) {
		t.Fatal("changed residents", err)
	}
	field, _ := b.sportsField()
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		moveTo(b, id, Placement{Cell: b.Businesses[0].Entry})
		if _, fail := b.watchWildlife(id); fail == nil {
			t.Fatal("indoors")
		}
		moveTo(b, id, Placement{Cell: field})
		seen := map[string]bool{}
		missed := false
		for b.now = 0; b.now < minutesPerDay; b.now++ {
			effect, fail := b.watchWildlife(id)
			if fail != nil || effect.message == "" {
				t.Fatal("outside", fail)
			}
			if effect.kind == "wildlife_seen" {
				seen[effect.message] = true
			} else {
				missed = true
			}
		}
		if !missed || len(seen) < 2 {
			t.Fatal(id, seen, missed)
		}
	}
	b.Setting = "colony"
	for _, a := range b.wildResidents() {
		if a.kind == "squirrel" || a.kind == "fox" {
			t.Fatal(a.kind)
		}
		if b.wildStage(a, field.FloorID, 19*60) != "" {
			t.Fatal("day bird active at midnight")
		}
	}
}
