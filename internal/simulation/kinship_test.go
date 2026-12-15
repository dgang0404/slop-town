// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// natures sets four traits. The outgoing level is the seed's and is left be,
// so it can add at most one shared end or clash.
func natures(b *Town, id string, curious, careful, warm, nerves int) {
	withTraits(b, id, func(e *SpatialEntity) {
		e.Curious, e.Careful, e.Warm, e.Nerves = curious, careful, warm, nerves
	})
}

// strangers are two grown-up townsfolk from different homes, liking each other not at all.
func strangers(t *testing.T, b *Town) (string, string) {
	t.Helper()
	for n := 1; n <= b.townsfolkCount(); n++ {
		for m := n + 1; m <= b.townsfolkCount(); m++ {
			a, c := b.TownsfolkID(n), b.TownsfolkID(m)
			if b.homeOf(a) != b.homeOf(c) && b.Entities[a].Affection[c] == 0 && b.Entities[c].Affection[a] == 0 {
				return a, c
			}
		}
	}
	t.Fatal("no two strangers in town")
	return "", ""
}

// Kindred spirits warm to each other an extra step at a time; people at odds
// take two warm moments to warm one step, keeping the first as a half step;
// and people of middling nature warm as usual. Trust is untouched.
func TestClashesAndKinship(t *testing.T) {
	t.Parallel()
	c := townWith(t, 1, TownTown, 0, -1, nil)
	b := c.town
	a, o := strangers(t, b)

	natures(b, a, 2, 2, 2, 2)
	natures(b, o, 2, 2, 2, 2) // Four ends shared.
	if b.Suits(a, o) != "kindred" || b.Suits(o, a) != "kindred" {
		t.Fatal("not kindred", b.fit(a, o))
	}
	if kindred, _ := b.Kin(a); !slices.Contains(kindred, o) {
		t.Fatal("Kin doesn't list them", kindred)
	}
	b.warmTo(a, o)
	if got := b.Entities[a].Affection[o]; got != 2 {
		t.Fatal("kindred spirits warmed", got, "steps, not 2")
	}

	natures(b, o, 8, 8, 5, 8) // Three clashes, and middling warmth.
	if b.Suits(a, o) != "at odds" {
		t.Fatal("not at odds", b.fit(a, o))
	}
	b.warmTo(o, a)
	if b.Entities[o].Affection[a] != 0 || !b.Entities[o].HalfWarm[a] {
		t.Fatal("the first warm moment did more than a half step", b.Entities[o])
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	b.warmTo(o, a)
	if b.Entities[o].Affection[a] != 1 || b.Entities[o].HalfWarm != nil {
		t.Fatal("two warm moments didn't make one step", b.Entities[o])
	}
	if b.Entities[o].Trust[a] != 0 {
		t.Fatal("trust moved")
	}

	natures(b, o, 5, 5, 5, 5)
	before := b.Entities[a].Affection[o]
	b.warmTo(a, o)
	if b.Suits(a, o) != "" || b.Entities[a].Affection[o] != before+1 {
		t.Fatal("a middling nature didn't warm as usual", b.Entities[a].Affection[o], before)
	}
}

// Towns from before it warm as they did.
func TestKinshipOnlyInNewTowns(t *testing.T) {
	t.Parallel()
	b := feelingsTown(t, 42).town
	const guest, clerk = "town/guest", "town/clerk"
	natures(b, guest, 2, 2, 5, 2)
	natures(b, clerk, 8, 8, 5, 8)
	b.warmTo(clerk, guest)
	if b.Entities[clerk].Affection[guest] != 1 || b.Suits(clerk, guest) != "" {
		t.Fatal("an older town changed", b.Entities[clerk])
	}
	withTraits(b, clerk, func(e *SpatialEntity) { e.HalfWarm = map[string]bool{guest: true} })
	if b.Validate() == nil {
		t.Fatal("a half step in an older town was accepted")
	}
}

// A half step toward something that isn't a person, or toward oneself, is rejected.
func TestBrokenHalfStepsAreRejected(t *testing.T) {
	t.Parallel()
	for name, half := range map[string]func(string) map[string]bool{
		"a spoon":  func(string) map[string]bool { return map[string]bool{"town/object-2": true} },
		"oneself":  func(id string) map[string]bool { return map[string]bool{id: true} },
		"not held": func(string) map[string]bool { return map[string]bool{"town/player": false} },
	} {
		b := townWith(t, 1, TownTown, 0, -1, nil).town
		id := b.TownsfolkID(1)
		withTraits(b, id, func(e *SpatialEntity) { e.HalfWarm = half(id) })
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
