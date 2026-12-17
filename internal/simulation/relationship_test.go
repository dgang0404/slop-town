// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func TestRestoreInvalidIntroduction(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	porter := workerID(t, c.town, 1)
	if err := c.clock.Advance(1); err != nil {
		t.Fatal(err)
	}
	const player = "town/player"
	first := NotebookEntry{Tick: 1, SourceSequence: 2, Action: ActionIntroduce, Subject: player, Target: porter}
	second := first
	second.SourceSequence++
	if !restores(t, c.town, c) {
		t.Fatal("the untouched town doesn't load")
	}
	for _, tc := range []struct {
		owner string
		notes []NotebookEntry
	}{
		{"town/nobody", []NotebookEntry{first}},
		{porter, []NotebookEntry{first, second}},
	} {
		saved := c.town.Notebooks
		c.town.Notebooks = map[string][]NotebookEntry{tc.owner: tc.notes}
		raw, err := c.town.Snapshot()
		c.town.Notebooks = saved
		if err != nil {
			t.Fatal(err)
		}
		_, err = RestoreTown(raw, c.scope.WorldID, c.clock)
		if err == nil {
			t.Fatalf("invalid introduction accepted: %+v", tc)
		}
		t.Log(tc.owner, len(tc.notes), err)
	}
}
