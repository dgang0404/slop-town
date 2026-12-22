// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// The map is told what each fixed thing is, so the loo, the seat, the
// cupboard and the coop each get their own picture, while things with no
// such word are drawn by their kind (owner, 22 December 2026).
func TestFixedThingsSayWhatTheyAre(t *testing.T) {
	for id, want := range map[string]string{
		"town/floor-3/toilet": "toilet", "town/conveniences": "toilet", "town/floor-3/washstand": "washstand",
		"town/home-7/seat": "seat", "town/home-7/cupboard": "cupboard", "town/laying-coop": "coop",
		"town/food-stand": "stand", "town/interior/bench": "station", "town/stand-food": "", "town/home-7/bed": "",
	} {
		if got := fixedLook(id); got != want {
			t.Errorf("fixedLook(%q) = %q, want %q", id, got, want)
		}
	}
}

// A caught bug shows on the map: in its jar, or held beside its catcher.
func TestTheMapShowsACaughtBug(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	me := b.playerID()
	e := b.Entities[me]
	e.Collecting = &BugCatch{Caught: "ladybird"}
	b.Entities[me] = e
	if held, ok := b.heldBug(me, e); !ok || held.Kind != "bug" || held.Look != "held" {
		t.Fatalf("a bug held in the hand isn't drawn: %+v", held)
	}
	if b.jarLook(me) != "jar" {
		t.Fatal("an empty jar shows a bug")
	}
	e.Collecting.InJar = true
	b.Entities[me] = e
	if _, ok := b.heldBug(me, e); ok || b.jarLook(me) != "jar-full" {
		t.Fatal("a bug in its jar isn't drawn in the jar")
	}
	if b.jarLook("") != "jar" {
		t.Fatal("a jar on the floor shows a bug")
	}
}
