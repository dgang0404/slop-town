// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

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

// Each bug jar has a name of its own (an old biscuit tin, a battered
// matchbox), and is still a bug jar to the shop, to bug catching and to
// whoever asks for one by either name.
func TestEachBugJarHasItsOwnName(t *testing.T) {
	b := fullTownCoordinator(t, 7).town
	names := map[string]bool{}
	for i := range 30 {
		id := fmt.Sprintf("test/jar-%d", i)
		b.Entities[id] = SpatialEntity{Name: "bug jar", Kind: Item, Portable: true}
		b.nameWare(id)
		e := b.Entities[id]
		if e.wareName() != "bug jar" || e.Name == "" || strings.ContainsAny(e.Name, "{}~") {
			t.Fatalf("jar %s is named %q, ware %q", id, e.Name, e.Ware)
		}
		seen := Observation{Targets: []ObservedTarget{{Ref: id, Name: e.Name, Also: e.Ware}}}
		last := e.Name[strings.LastIndex(e.Name, " ")+1:]
		for _, ask := range []string{"bug jar", "jar", e.Name, last} {
			if got := seen.MatchingTargets(ask); len(got) != 1 {
				t.Fatalf("asking for %q doesn't find the %s", ask, e.Name)
			}
		}
		names[e.Name] = true
	}
	if len(names) < 4 {
		t.Errorf("only %d jar names in 30 jars", len(names))
	}
}

// Loose and carried things are drawn by what they are, from a word in their
// name, and every such word has its picture in the map's tileset.
func TestThingsPeopleCarrySayWhatTheyAre(t *testing.T) {
	for name, want := range map[string]string{
		"loaf of bread": "baked", "tin of throat sweets": "tin", "pair of kippers": "fish", "calming tea": "drink",
		"bundle of lavender": "herbs", "recipe book": "book", "spare key": "key", "pocket watch": "clock",
		"felt hat": "hat", "box of candles": "candle", "old fiddle": "music", "wooden spoon": "", "kite": "toy",
	} {
		if got := itemLook(name); got != want {
			t.Errorf("itemLook(%q) = %q, want %q", name, got, want)
		}
	}
	data, err := os.ReadFile("../view/assets/tileset.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range itemLooks {
		if !strings.Contains(string(data), `"item.`+l.look+`"`) {
			t.Errorf("no picture for item.%s", l.look)
		}
	}
}
