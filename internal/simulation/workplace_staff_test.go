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
	setup := townCatalog(TownSetup{Town: TownCustom, Population: 12, Difficulty: Hard, BusinessesChosen: true,
		Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food,
		Workplace: func(draw func(string) uint64) (catalog.Workplace, error) {
			work, err := lexicon.Workplace(draw)
			work.Staff = append(work.Staff, catalog.StaffPost{Role: "porter", Station: "street"})
			return work, err
		}})
	scope := Scope{"town", "main"}
	c, err := setup.NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	id := "town/" + b.Staff[2].PersonID
	first := "town/" + b.Staff[1].PersonID
	player := b.playerID()
	if first == id || b.role(first) != "porter" || b.role(id) != "porter" || b.Staff[1].PersonID == "porter" {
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
	if !slices.Equal(reopened.Staff, b.Staff) {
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
