// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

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
