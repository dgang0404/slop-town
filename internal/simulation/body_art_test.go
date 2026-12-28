// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Some of a town has tattoos and piercings, a few have more than that, and no two
// of somebody's are in one place.
func TestSomeOfTheTownHasTattoos(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	grown, have := 0, map[string]int{}
	for seed := range int64(40) { // The same people, as forty towns would have them.
		b.Seed = seed
		for _, id := range b.Residents() {
			if b.isChild(id) {
				for part := range bodyArtMost {
					if b.lookPart(id, part) != "" || strings.Contains(strings.Join(b.looksSeen(id), " "), "tattoo") {
						t.Fatal("a child's", b.looks(id))
					}
				}
				continue
			}
			grown++
			seen := strings.Join(b.looksSeen(id), " ")
			if strings.Contains(seen, "Under the") {
				t.Fatal("seen through the clothes:", seen)
			}
			for part, most := range bodyArtMost {
				lines, about := b.artLines(id, part), []string{}
				if len(lines) > most || !slices.Equal(lines, b.artLines(id, part)) || b.lookPart(id, part) != strings.Join(lines, " ") {
					t.Fatal(part, lines)
				}
				if len(lines) > 0 {
					have[part]++
				}
				for _, l := range lines {
					f := b.lookFeature(part, l)
					if l == bodyArtNone[part] || slices.Contains(about, f) {
						t.Fatal(lines)
					}
					about = append(about, f)
				}
			}
		}
	}
	for part, share := range bodyArtShare {
		if in := have[part] * 100 / grown; grown < 100 || in > share.most+10 || in < share.least-10 || have[part] == 0 {
			t.Error(part, have[part], "of", grown)
		}
	}
	t.Log(grown, have)
}

// The player's own are what they picked, none if they picked none, and what's under
// the clothes is theirs to know.
func TestThePlayersOwnTattoos(t *testing.T) {
	under, on := "Under the clothes, there’s a small tattoo of a heart over the heart.", "There’s a tattoo of a star on the back of one hand."
	setup := TownSetup{Town: TownCustom, Population: 30, Self: &Self{Look: map[string]string{"tattoo": under + "\n" + on, "piercing": bodyArtNone["piercing"]}}}
	c, err := fullTown(setup).NewCoordinator(Scope{"town", "main"}, 11)
	if err != nil {
		t.Fatal(err)
	}
	me := c.town.playerID()
	said, seen := strings.Join(c.town.AboutSelf(me), " "), strings.Join(c.town.looksSeen(me), " ")
	if !strings.Contains(said, under) || !strings.Contains(said, on) || strings.Contains(said, "No piercings") {
		t.Error(said)
	}
	if strings.Contains(seen, under) || !strings.Contains(seen, on) || strings.Contains(seen, "No piercings") || strings.Contains(seen, "ear is pierced") {
		t.Error(seen)
	}
}
