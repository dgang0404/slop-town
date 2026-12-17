// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestPracticeCatalogUsesStartingRoom(t *testing.T) {
	t.Parallel()
	b, err := fullTown(TownSetup{Workplace: foodWorkplace, FoodCatalog: lexicon.Food}).Generate("town", NewTimeline(42))
	if err != nil {
		t.Fatal(err)
	}
	if b.InteriorID != "town/workplace-1" || b.InteriorKind == "" || b.SupplyHolder != "town/workplace-1/supplies" {
		t.Fatal(b.InteriorID, b.InteriorKind, b.SupplyHolder)
	}
	if _, legacy := b.Entities["town/crate"]; legacy {
		t.Fatal("legacy crate remained")
	}
	if b.Home == nil {
		t.Fatal("practice needs a home for place memory")
	}
}

func TestPracticeStaffWorksSavedShift(t *testing.T) {
	t.Parallel()
	setup := TownSetup{Town: TownVillage, Difficulty: SuperHard}
	setup.Workplace = func(kind string, draw func(string) uint64) (catalog.Workplace, error) {
		work, err := foodWorkplace(kind, draw)
		if err != nil {
			return work, err
		}
		job := work.Jobs["chef"]
		job.Start, job.End = 8*60, 9*60
		work.Jobs["chef"] = job
		work.Staff = append(work.Staff, work.Staff[0])
		return work, nil
	}
	clock := NewTimeline(1)
	b, err := setup.Generate("town", clock)
	if err != nil {
		t.Fatal(err)
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	b, err = RestoreTown(data, "town", clock)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.staff) != 3 || b.staff[0].Role != "chef" || b.staff[1].Role != "salesperson" || b.staff[2].Role != "chef" || b.Home == nil { // In a full town a townsperson puts the player up, not the staff.
		t.Fatal(b.staff, b.Home)
	}
	for _, id := range []string{"town/" + b.staff[0].PersonID, "town/" + b.staff[2].PersonID} { // Hired townsfolk (staff.go).
		if b.Entities[id].MakingBouts != 1 {
			t.Fatal("missing starting skill", id)
		}
		if _, s := b.shiftStation(id, 59); s != "" {
			t.Fatal("worked early", id, s)
		}
		if _, s := b.shiftStation(id, 60); s == "" {
			t.Fatal("missed assigned shift", id)
		}
		if _, s := b.shiftStation(id, 120); s != "" {
			t.Fatal("worked late", id, s)
		}
	}
	if !strings.Contains(b.Entities["town/clerk"].Name, " ") || !strings.Contains(b.Entities["town/"+b.staff[1].PersonID].Name, " ") || b.isStaffMember("town/clerk") || b.experiencedAt("town/clerk", "strength") {
		t.Fatal("table clerk and workplace staff mixed up")
	}
}
