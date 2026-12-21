// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Everyone has a look of their own, and people differ in every part of it.
func TestEveryoneHasALook(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	seen, children := map[string]map[string]bool{}, 0
	for _, id := range b.Residents() {
		if b.isChild(id) {
			children++
			if len(b.looks(id)) != len(childLook) {
				t.Fatal(b.looks(id))
			}
			continue
		}
		for _, part := range LookParts() {
			said := b.lookPart(id, part)
			if part == "mark2" && said == b.lookPart(id, "mark") {
				t.Fatal("the same thing noticed twice", said)
			}
			if seen[part] == nil {
				seen[part] = map[string]bool{}
			}
			seen[part][said] = true
			if !strings.HasSuffix(said, ".") || strings.ContainsAny(said, "{}") {
				t.Fatal(part, said)
			}
		}
	}
	for _, part := range LookParts() {
		if len(seen[part]) < 5 {
			t.Error("everyone's is alike:", part, seen[part])
		}
	}
	if children == 0 {
		t.Fatal("no children to look at")
	}
}

// What the player picks is what they know and what others see. The rest is
// the seed's, the same as if they'd picked nothing.
func TestThePlayerPicksPartOfALook(t *testing.T) {
	words, err := LookWords(lexicon.Pattern)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range LookParts() {
		if len(words[part]) < 8 {
			t.Fatal("too few", part, words[part])
		}
	}
	setup := TownSetup{Town: TownCustom, Population: 30}
	plain, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	me := plain.town.playerID()
	want := words["hair"][0]
	if plain.town.lookPart(me, "hair") == want {
		want = words["hair"][1]
	}
	setup.Self = &Self{Look: map[string]string{"hair": want}}
	c, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range LookParts() {
		got := c.town.lookPart(me, part)
		if part == "hair" && got != want || part != "hair" && got != plain.town.lookPart(me, part) {
			t.Error(part, got)
		}
	}
	at := c.town.Entities[me].Placement.Cell
	withTraits(c.town, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt = false, 0 })
	if seen := c.town.closerAppearance(me, at, true); !c.town.dimAt(at) && !strings.Contains(seen, want) {
		t.Error("others see", seen)
	}
	if said := strings.Join(c.town.AboutSelf(me), " "); !strings.Contains(said, want) {
		t.Error("they say", said)
	}
	for _, bad := range []map[string]string{{"tail": "Long."}, {"hair": ""}, {"hair": "{hair}"}} {
		setup.Self = &Self{Look: bad}
		if _, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 11); err == nil {
			t.Error("took", bad)
		}
	}
}

// A save without the words still tells a look, the same each time.
func TestAnOldSaveHasLooks(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	me := b.playerID()
	for _, part := range LookParts() {
		delete(b.Phrases, "closer-"+part)
	}
	if a, z := strings.Join(b.looks(me), " "), strings.Join(b.looks(me), " "); a != z || strings.Count(a, ".") < len(plainLooks) {
		t.Fatal(a, z)
	}
}
