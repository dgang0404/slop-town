// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// The viewer shows a bug in the jar and one kept for good, by the name its
// finder knows, and the book they carry; not their jar, nor someone else's
// book (owner, 22 and 24 December 2026: the collection viewer).
func TestTheCollectionIsWhatYouHave(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	me := b.playerID()
	if len(b.Bugs) < 2 {
		t.Fatal("the town has too few bugs")
	}
	e := b.Entities[me]
	e.Collecting = &BugCatch{Caught: b.Bugs[0].ID, InJar: true, Collection: []string{b.Bugs[1].ID}}
	b.Entities[me] = e
	b.Entities["test/jar"] = SpatialEntity{Kind: Item, Name: "bug jar", Portable: true, Placement: Placement{HolderID: me}}
	b.Entities["test/book"] = SpatialEntity{Kind: Item, Name: "pocket book", Portable: true, Placement: Placement{HolderID: me}}
	someone := ""
	for _, id := range b.sortedActors() {
		if id != me {
			someone = id
			break
		}
	}
	b.Entities["test/their-book"] = SpatialEntity{Kind: Item, Name: "pocket book", Portable: true, Placement: Placement{HolderID: someone}}
	things := b.Collection(me)
	want := []CollectedThing{
		{Ref: "bug/" + b.Bugs[0].ID, Kind: "bug", Name: b.Bugs[0].Detail + " " + b.Bugs[0].Name, Where: KeptInJar, Bug: b.Bugs[0].ID},
		{Ref: "bug/" + b.Bugs[1].ID, Kind: "bug", Name: b.Bugs[1].Detail + " " + b.Bugs[1].Name, Where: KeptForGood, Bug: b.Bugs[1].ID},
	}
	if len(things) < 3 || things[0] != want[0] || things[1] != want[1] {
		t.Fatalf("the bugs are shown as %+v", things)
	}
	carried := 0
	for _, th := range things {
		switch th.Ref {
		case "test/jar", "test/their-book":
			t.Fatal("shown in the viewer:", th.Ref)
		case "test/book":
			if th.Kind != "book" || th.Where != KeptCarried {
				t.Fatalf("the book is shown as %+v", th)
			}
			carried++
		}
	}
	if carried != 1 {
		t.Fatal("the carried book isn't shown")
	}
}
