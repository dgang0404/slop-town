// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Front doors carry the family's name, with the number when two households
// share it.
func TestDoorsCarryTheFamilyName(t *testing.T) {
	t.Parallel()
	for seed := range int64(10) {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		names := map[string]bool{}
		for i := range b.Homes {
			h := &b.Homes[i]
			name := b.Entities[h.Door].Name
			if b.castHome(h) { // No family name: the street cast's flats go by number (cast_homes.go).
				if name != fmt.Sprint("door of number ", h.Number) {
					t.Fatal(seed, "cast door", name)
				}
				continue
			}
			if !strings.HasPrefix(name, b.familyName(h)+" door") || names[name] {
				t.Fatal(seed, "door", name)
			}
			names[name] = true
		}
	}
	if old := feelingsTown(t, 42).town; len(old.Homes) > 0 && !strings.HasPrefix(old.Entities[old.Homes[0].Door].Name, "door of number") {
		t.Fatal("an older town's doors were renamed")
	}
}

// A wait stops for someone who comes close, new in view or walking up, not
// for someone appearing far down the street.
func TestWaitsStopForThoseWhoComeClose(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	someone := b.TownsfolkID(1)
	moveTo(b, player, Placement{Cell: b.streetEnd()})
	sharp := b.Entities[player]
	sharp.Perception = maxPerception // Sharp enough to notice everyone passing (passing_by.go).
	b.Entities[player] = sharp
	at := b.Entities[player].Placement.Cell
	far, near := at, at
	far.Y -= 6
	near.Y -= 2
	stops := func(before, after Placement) bool {
		was := *b
		was.Entities = map[string]SpatialEntity{}
		for id, e := range b.Entities {
			was.Entities[id] = e
		}
		moveTo(&was, someone, before)
		now := *b
		now.Entities = map[string]SpatialEntity{}
		for id, e := range b.Entities {
			now.Entities[id] = e
		}
		moveTo(&now, someone, after)
		scene, err := (State{Clock: c.clock, Town: &now}).Scene(c.scope, player)
		if err != nil {
			t.Fatal(err)
		}
		stopped, _ := now.waitNoticed(&was, c.scope, player, nil, scene, b.now)
		return stopped
	}
	home := Placement{Cell: b.homeOf(someone).Entry}
	if stops(home, Placement{Cell: far}) {
		t.Fatal("someone appearing far down the street stopped the wait")
	}
	if !stops(home, Placement{Cell: near}) {
		t.Fatal("someone appearing close by didn't stop it")
	}
	if !stops(Placement{Cell: far}, Placement{Cell: near}) {
		t.Fatal("someone walking up didn't stop it")
	}
}
