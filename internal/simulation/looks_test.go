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
			if bodyArtMost[part] > 0 {
				continue // Not everybody has any (body_art_test.go).
			}
			if part == "mark2" && b.manyLooksOn("mark") {
				if said != "" {
					t.Fatal("a second thing noticed beside several", said)
				}
				continue
			}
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
		if part == "mark2" && b.manyLooksOn("mark") || bodyArtMost[part] > 0 {
			continue
		}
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

// The face, skin, voice, hands, arms and legs, what people notice and how
// someone carries themselves take one to three lines each, never two about
// the same thing; some people have one, some three (owner, 20 December 2026).
func TestSeveralLinesOnAPart(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	counts := map[int]int{}
	for _, id := range b.Residents() {
		if b.isChild(id) {
			continue
		}
		for _, part := range manyLooks {
			if bodyArtMost[part] > 0 {
				continue
			}
			if !b.manyLooksOn(part) {
				t.Fatal("no features for", part)
			}
			lines := b.someLooks(id, part)
			counts[len(lines)]++
			if len(lines) < 1 || len(lines) > lookMost {
				t.Fatal(part, lines)
			}
			about := map[string]bool{}
			for _, line := range lines {
				f := b.lookFeature(part, line)
				if about[f] {
					t.Fatal("two about", f, lines)
				}
				about[f] = true
			}
			if again := b.someLooks(id, part); strings.Join(again, " ") != strings.Join(lines, " ") || b.lookPart(id, part) != strings.Join(lines, " ") {
				t.Fatal("not the same for life", lines, again)
			}
		}
		strides := 0
		for _, part := range []string{"limbs", "carriage"} {
			for _, line := range b.someLooks(id, part) {
				if b.lookFeature(part, line) == "stride" {
					strides++
				}
			}
		}
		if strides > 1 {
			t.Fatal("how they walk is told twice", b.lookPart(id, "limbs"), b.lookPart(id, "carriage"))
		}
		if b.lookPart(id, "height") == "" || strings.Count(b.lookPart(id, "height"), ".") != 1 {
			t.Fatal("height takes one line", b.lookPart(id, "height"))
		}
	}
	for n := 1; n <= lookMost; n++ {
		if counts[n] == 0 {
			t.Fatal("nobody has", n, counts)
		}
	}
	// What the player keeps: several lines, one to a line, only on these parts.
	good := map[string]string{"face": "The chin is square.\nThe ears stick out a little."}
	if !validLook(good) {
		t.Fatal("refused", good)
	}
	for _, bad := range []map[string]string{
		{"hair": "The hair is dark, and cut short.\nThe head is shaved smooth."},
		{"face": "The chin is square.\nThe ears stick out a little.\nThe face is long and narrow.\nThe mouth turns up at one corner."},
		{"face": "\n"},
	} {
		if validLook(bad) {
			t.Error("took", bad)
		}
	}
}
