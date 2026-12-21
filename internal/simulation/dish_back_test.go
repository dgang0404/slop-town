// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Someone who saw another eat asks about it later, answered by the eater's
// own seeded taste, once (dish_back.go).
func TestAMealSeenIsAskedAboutLater(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	var food string
	for id, f := range b.Entities {
		if f.Food && f.Kind == Item && !f.Drink {
			food = id
			break
		}
	}
	if food == "" {
		t.Fatal("no food in town")
	}
	folk := b.townsfolkIDs()
	a, z := folk[0], folk[1]
	makeClose(b, a, z)
	b.makeGone(food)
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[a] = append(b.Notebooks[a], NotebookEntry{Tick: b.now, Subject: z, Action: ActionEat, Target: food})
	if _, soon := b.dishChoice(a, z); soon {
		t.Fatal("asked about a meal at once")
	}
	b.now += 90
	c, ok := b.dishChoice(a, z)
	if !ok {
		t.Fatal("never asked about the meal")
	}
	x := b.dishBack(a, z, c).payload.Dialogue
	t.Log(x.Words, " / ", x.Reply, " / ", x.ThreadOn)
	name := b.Entities[food].Name
	want := "dish_back_not"
	if b.likesFood(z, name) {
		want = "dish_back_liked"
	}
	if !strings.Contains(x.Words, name) || !strings.Contains(b.Phrases[wordListPrefix+want], x.Reply) || strings.ContainsAny(x.Words+x.Reply, "{_") {
		t.Fatal("not true to their taste:", x)
	}
	if b.likesFood(z, name) != b.likesFood(z, name) {
		t.Fatal("taste changed")
	}
	if _, twice := b.dishChoice(a, z); twice {
		t.Fatal("asked twice")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}
