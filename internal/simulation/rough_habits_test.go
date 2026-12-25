// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// A pack with many rough words, so favourites can show.
func manyRoughWords() *TownContent {
	var words []TaggedWord
	for i := range 12 {
		words = append(words, TaggedWord{Role: "exclamation", List: "rough", Word: fmt.Sprintf("Blast%d", i), Tags: map[string]string{"era": "present"}})
	}
	words = append(words, TaggedWord{Role: "adjective", List: "rough", Word: "rotten", Tags: map[string]string{"era": "present"}})
	c, err := ComposeContent([]Pack{{Ref: PackRef{"rough-many", 1}, Themes: []string{ThemeRoughTalk}, Words: words}})
	if err != nil {
		panic(err)
	}
	return c
}

// Each person says their own favourite swear words far more than the rest,
// and picks up words from people they like (rough_habits.go).
func TestSwearingHabits(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, manyRoughWords()).town
	var a, z string
	for _, id := range b.sortedActors() {
		if !b.isChild(id) && id != b.playerID() {
			if a == "" {
				a = id
			} else if z == "" {
				z = id
			}
		}
	}
	slot := "{exclamation:rough}"
	all := b.roughFits(a, slot)
	if len(all) != 12 {
		t.Fatal("words that fit:", all)
	}
	fav := b.roughFavouriteWords(a, slot, all)
	if len(fav) != roughFavourites {
		t.Fatal("favourites:", fav)
	}
	if slices.Equal(fav, b.roughFavouriteWords(z, slot, all)) {
		t.Fatal("two people with the same favourites")
	}
	// Said many times, the favourites come up far more than the rest.
	counts := map[string]int{}
	for n := range 300 {
		b.now = int64(n + 1)
		line := b.lineAt("rough-line", "{exclamation:rough}! That's {adjective:rough}.", nil, wordMoment{person: a, key: "test", tick: b.now})
		for _, w := range all {
			if len(line) >= len(w) && line[:len(w)+1] == w+"!" {
				counts[w]++
			}
		}
	}
	favN := counts[fav[0]] + counts[fav[1]]
	if favN < 150 {
		t.Fatal("favourites said only", favN, "times of 300:", counts)
	}
	// Picking up: a friend who takes it well may take one of the speaker's favourites.
	withTraits(b, z, func(e *SpatialEntity) { e.Affection = map[string]int{a: likedLevel + 2} })
	picked := false
	for n := 0; n < 200 && !picked; n++ {
		b.now = int64(1000 + n)
		b.pickUpRough(a, z)
		for s, words := range b.Entities[z].RoughPicked {
			for _, w := range words {
				if slices.Contains(b.roughFavouriteWords(a, s, b.roughFits(a, s)), w) {
					picked = true
				}
			}
		}
	}
	if !picked {
		t.Fatal("a friend never picked up a word")
	}
	if got := b.roughFavouriteWords(z, slot, all); len(b.Entities[z].RoughPicked[slot]) > 0 && !slices.Contains(got, b.Entities[z].RoughPicked[slot][0]) {
		t.Fatal("a picked-up word isn't among their favourites:", got)
	}
}
