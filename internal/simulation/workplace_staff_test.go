// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// An extra post in a workplace definition counts toward the same town size,
// takes ordinary shifts and survives a restart.
func TestWorkplaceStaffFromDefinition(t *testing.T) {
	t.Parallel()
	setup := townCatalog(TownSetup{Town: TownCustom, Population: 12, Difficulty: Hard, BusinessesChosen: true, FoodCatalog: lexicon.Food,
		Workplace: func(kind string, draw func(string) uint64) (catalog.Workplace, error) {
			work, err := foodWorkplace(kind, draw)
			work.Staff = append(work.Staff, catalog.StaffPost{Role: "porter", Station: "front"})
			return work, err
		}})
	scope := Scope{"town", "main"}
	c, err := setup.NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	id := "town/" + b.staff[2].PersonID
	first := "town/" + b.staff[1].PersonID
	player := b.playerID()
	if first == id || b.role(first) != "porter" || b.role(id) != "porter" || b.staff[1].PersonID == "porter" {
		t.Fatal("expected separate person IDs for the same job")
	}
	n1, _ := b.phoneLine(first)
	n2, _ := b.phoneLine(id)
	if n1 == "" || n1 == n2 || b.addressOf(first) == b.addressOf(id) {
		t.Fatal("shared contact details")
	}
	if b.Entities[id].Placement != b.Entities[first].Placement {
		t.Fatal("expected both porters at their station")
	}
	moveTo(b, player, b.Entities[id].Placement)
	if r := c.Submit(player, spatialProposal(c, "meet-one-porter", ActionIntroduce, ActionArgs{Target: id})); r.Status != "accepted" {
		t.Fatal(r)
	}
	b = c.town
	for range 3 {
		b.warmTo(player, id)
		b.warmTo(id, player)
	}
	if b.Entities[player].Affection[id] == 0 || b.Entities[id].Affection[player] == 0 {
		t.Fatal("relationship did not develop")
	}
	otherLevel := b.Entities[player].Affection[first]

	if !b.hasJob(id) || len(b.Census()) != 12 || b.townsfolkCount() != 10 { // The staff are among the townsfolk (staff.go).
		t.Fatal("extra post missing from staff, starting station or population")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := RestoreTown(data, scope.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	if !reopened.recognizes(id, player) || reopened.recognizes(first, player) || reopened.Entities[player].Affection[id] != b.Entities[player].Affection[id] || reopened.Entities[player].Affection[first] != otherLevel || reopened.Entities[id].Affection[player] != b.Entities[id].Affection[player] {
		t.Fatal("workers lost individual memories or relationships")
	}
	if !slices.Equal(reopened.staff, b.staff) {
		t.Fatal("lost workplace roster")
	}
	events, _, err := reopened.advanceResidents(c.clock, Event{Scope: scope, ActorID: "town/player"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(events, func(e Event) bool { return e.ActorID == id }) && !reopened.offWork(id, 1) { // Unless it's their day off (days_off.go).
		t.Fatal("extra worker missed shift")
	}
}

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
