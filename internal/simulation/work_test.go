// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// The workplace's making is whatever its keeper makes, by action, not one
// named "make": renamed "forge", it is still the making, the day's batch,
// and what "make" means (full-town-cleanup.md, step 3, part 4, piece 6).
func TestTheMakingIsTheKeepersWhateverItsName(t *testing.T) {
	t.Parallel()
	c := fullTown(TownSetup{})
	co, err := c.NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := co.town
	if b.makingAction() != "make" {
		t.Fatal(b.makingAction())
	}
	words := b.Tasks["make"]
	delete(b.Tasks, "make")
	b.Tasks["forge"] = words
	for role, j := range b.WorkJobs {
		if j.Prep.Action == "make" {
			j.Prep.Action = "forge"
		}
		if j.Front.Action == "make" {
			j.Front.Action = "forge"
		}
		b.WorkJobs[role] = j
	}
	if b.makingAction() != "forge" || b.making() != words || b.workingAt(player) != "forge" {
		t.Fatal(b.makingAction(), b.making())
	}
	if d, ok := b.chosenTask(player, ActionArgs{Task: "make"}); !ok || d.Action != "forge" {
		t.Fatal(d, ok)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Any kind of place can be the workplace, built from the street's data: a
// smithy, a bank, a barber's, a pub. Its keeper's work is at its station,
// whatever the station is for, and the player can work it there
// (full-town-cleanup.md, step 3, part 4, piece 6).
func TestAnyKindCanBeTheWorkplace(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"smithy", "bank", "barber", "pub"} {
		setup := fullTown(TownSetup{Difficulty: Hard})
		setup.Workplace = func(draw func(string) uint64) (catalog.Workplace, error) { return lexicon.WorkplaceOf(kind, draw) }
		c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(kind, err)
		}
		b := c.town
		if b.InteriorKind != kind {
			t.Fatal(kind, b.InteriorKind)
		}
		keeper := b.WorkJobs[b.staffPosts()[0].Role].Prep
		me := b.Entities[player]
		me.Placement.Cell = b.PrepCell
		b.Entities[player] = me
		if d, ok := b.chosenTask(player, ActionArgs{}); !ok || d.Action != keeper.Action {
			t.Fatal(kind, "at the station, not the keeper's work:", d, keeper)
		}
		m := b.Tasks[keeper.Action]
		results := runLong(t, c, player, ActionWork, ActionArgs{Task: keeper.Action})
		if len(results) == 0 || (results[0].Message != m.Rough && results[0].Message != m.Good) {
			t.Fatal(kind, results)
		}
		if !restores(t, c.town, c) {
			t.Fatal(kind, "doesn't restore")
		}
	}
}
