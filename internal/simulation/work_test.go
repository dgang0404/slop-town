// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"reflect"
	"slices"
	"strings"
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
	co, err := c.NewCoordinator(Scope{"town", "main"}, stockedSeed(t))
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
	if b.PlayerWork != nil && b.PlayerWork.Action == "make" {
		b.PlayerWork.Action = "forge" // The player's own, if they make (player_job.go).
	}
	if b.makingAction() != "forge" || !reflect.DeepEqual(b.making(), words) || b.workingAt(player) != "forge" {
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
// whatever the station is for; the player has one of its roles, and works
// that role's task where it's done (full-town-cleanup.md, step 3, part 4,
// piece 6).
func TestAnyKindCanBeTheWorkplace(t *testing.T) {
	t.Parallel()
	for i, kind := range []string{"smithy", "bank", "barber", "pub", "school", "library"} {
		setup := fullTown(TownSetup{Difficulty: Hard})
		setup.Workplace = func(_ string, draw func(string) uint64) (catalog.Workplace, error) {
			return lexicon.Workplace(kind, draw)
		}
		c, err := setup.NewCoordinator(Scope{"town", "main"}, int64(40+i))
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
		if !slices.ContainsFunc(b.tasksInReach(player), func(d catalog.Duty) bool { return d.Action == keeper.Action }) {
			t.Fatal(kind, "the station doesn't offer the keeper's work:", b.tasksInReach(player), keeper)
		}
		own := b.PlayerWork
		if b.PlayerJob == "" || own == nil || b.Career(player) != b.PlayerJob+" at the "+b.Workplace() {
			t.Fatal(kind, "the player has no job there:", b.PlayerJob, b.Career(player))
		}
		me.Placement.Cell = b.dutySpot(own.Equipment)
		if slices.Contains([]string{"bench", "desk", "chair"}, own.Equipment) {
			me.Placement.Cell = b.PrepCell
		}
		b.Entities[player] = me
		if d, ok := b.chosenTask(player, ActionArgs{}); !ok || d.Action != own.Action {
			t.Fatal(kind, b.PlayerJob, "isn't offered their own work:", d.Action, own.Action)
		}
		m := b.Tasks[own.Action]
		results := runLong(t, c, player, ActionWork, ActionArgs{})
		if len(results) == 0 || !matchesGrade(c.town, player, m, results[0].Message) {
			t.Fatal(kind, b.PlayerJob, results)
		}
		if !restores(t, c.town, c) {
			t.Fatal(kind, "doesn't restore")
		}
	}
}

func matchesGrade(b *Town, id string, m catalog.TaskWords, line string) bool {
	grade := b.Entities[id].Record.Grade
	if grade < mishap || grade > fine {
		return false
	}
	if grade >= sound {
		return strings.HasPrefix(line, m.Good)
	}
	return strings.HasPrefix(line, m.Rough)
}
