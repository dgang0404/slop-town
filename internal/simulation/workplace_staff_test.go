// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// The workplace's entry holds its people, as a shop's does: its first post
// keeps it, its other posts and then its hands help, each with a role and a
// station, and loading reads the posts and hands back from it
// (full-town-cleanup.md, step 3, part 4, piece 3, piece 2).
func TestWorkplaceEntryHoldsItsPeople(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownCustom, 100, -1, nil)
	b := c.town
	bz := b.workplaceEntry()
	if bz == nil || len(b.hands) == 0 {
		t.Fatal("no workplace entry or hands")
	}
	want := []string{"town/" + b.staff[0].PersonID}
	for _, post := range b.staff[1:] {
		want = append(want, "town/"+post.PersonID)
	}
	for _, h := range b.hands {
		want = append(want, h.ID)
	}
	if !slices.Equal(staffOf(bz), want) || bz.Job != b.staff[0].Role || bz.Posts != len(b.staff) || len(bz.Stations) != len(want) {
		t.Fatal(staffOf(bz), want, bz.Job, bz.Posts, bz.Stations)
	}
	if b.workplaceOf(bz.Worker) != nil {
		t.Fatal("the workplace's keeper counted as a shop's")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := RestoreTown(data, "town", c.clock)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(restored.staff, b.staff) || !slices.Equal(restored.hands, b.hands) {
		t.Fatal(restored.staff, restored.hands)
	}
	broken := *bz
	broken.Stations = broken.Stations[1:]
	if validWorkforce(&broken) == nil {
		t.Fatal("a missing station passed")
	}
}
