// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"testing"
)

// A subject nobody could teach is read up on at the library: the sitting
// goes over its next step, and reading at home doesn't (learning_chain.go).
func TestBooksWhenNoTeacher(t *testing.T) {
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 4)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	var books *Business
	for i := range b.Businesses {
		if k := b.kindOf(&b.Businesses[i]).ID; k == "library" || k == "bookshop" {
			books = &b.Businesses[i]
			break
		}
	}
	if books == nil {
		t.Skip("no library or bookshop at seed 4")
	}
	key := ""
	for _, k := range slices.Sorted(maps.Keys(b.Rules.Skills)) {
		if len(b.Rules.Skills[k].Steps) > 1 {
			key = k
			break
		}
	}
	if key == "" {
		t.Fatal("no subject with steps")
	}
	for _, id := range []string{b.playerID(), b.sortedActors()[1]} {
		b.wantsToReadUp(id, key)
		if b.Entities[id].ReadUp != key {
			t.Fatal(id, "subject not kept")
		}
		e := b.Entities[id]
		if home := b.homeOf(id); home != nil {
			e.Placement = Placement{Cell: home.Entry}
			b.readUp(&e)
			if e.Teaching.Heard[key] != 0 || e.ReadUp != key {
				t.Fatal(id, "read up at home, with no books")
			}
		}
		e.Placement = Placement{Cell: books.Entry}
		b.readUp(&e)
		if e.Teaching.Heard[key] != 1 || e.ReadUp != "" {
			t.Fatal(id, "the books didn't go over the next step:", e.Teaching.Heard[key], e.ReadUp)
		}
		b.readUp(&e)
		if e.Teaching.Heard[key] != 1 {
			t.Fatal(id, "read up twice on one wish")
		}
		e.Teaching.Heard = map[string]int{key: len(b.Rules.Skills[key].Steps)}
		e.ReadUp = ""
		b.Entities[id] = e
		b.wantsToReadUp(id, key)
		if b.Entities[id].ReadUp != "" {
			t.Fatal(id, "wants to read up on what they know all of")
		}
	}
}
