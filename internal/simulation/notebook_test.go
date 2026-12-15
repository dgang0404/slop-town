// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

func TestNotebookRestoreChecksSightings(t *testing.T) {
	t.Parallel()
	const player, baker = "town/player", "town/baker"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if r := c.Submit(player, spatialProposal(c, "first", ActionRest, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
	good := NotebookEntry{Tick: 1, SourceSequence: 2, Subject: player, Action: ActionRest}
	for _, tc := range []struct {
		owner   string
		entries []NotebookEntry
	}{
		{"town/object-2", []NotebookEntry{good}},
		{player, []NotebookEntry{good}},
		{baker, []NotebookEntry{good, good}},
		{baker, []NotebookEntry{{Tick: 2, SourceSequence: 2, Subject: player, Action: ActionRest}}},
		{baker, []NotebookEntry{{Tick: 1, SourceSequence: 2, Subject: player, Action: ActionClose, Target: "town/object-2"}}},
	} {
		c.town.Notebooks = map[string][]NotebookEntry{tc.owner: tc.entries}
		data, err := c.town.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, "town", c.clock); err == nil {
			t.Fatalf("accepted invalid notebook %+v", tc)
		}
	}
}
