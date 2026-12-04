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
	setup := BakerySetup{SecondTable: true, MinuteClock: true, Town: TownCustom, Population: 12, BusinessesChosen: true,
		Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food,
		Workplace: func(draw func(string) uint64) (catalog.Workplace, error) {
			work, err := lexicon.Workplace(draw)
			work.Staff = append(work.Staff, catalog.StaffPost{Role: "assistant", Station: "street"})
			return work, err
		}}
	scope := Scope{"town", "main"}
	clock := NewTimeline(42)
	b, err := setup.Generate(scope.WorldID, clock)
	if err != nil {
		t.Fatal(err)
	}
	id := "town/assistant"
	if !b.hasJob(id) || len(b.Census()) != 12 || b.townsfolkCount() != 7 || b.Entities[id].Placement != b.Entities["town/porter"].Placement {
		t.Fatal("extra post missing from staff, starting station or population")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := RestoreBakery(data, scope.WorldID, clock)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(reopened.Staff, b.Staff) {
		t.Fatal("lost workplace roster")
	}
	events, _, err := reopened.advanceResidents(clock, Event{Scope: scope, ActorID: "town/player"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(events, func(e Event) bool { return e.ActorID == id }) {
		t.Fatal("extra worker missed shift")
	}
}
