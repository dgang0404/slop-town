// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestKneadAtThePrepBench(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	baker := castID(t, c.town, "baker")
	if c.town.ContentVersion < bakingContentVersion {
		t.Fatalf("content version %d", c.town.ContentVersion)
	}
	if c.town.Entities[baker].MakingBouts != 1 {
		t.Fatal("baker should start with baking experience")
	}
	knead := spatialProposal(c, "knead", ActionWork, ActionArgs{})
	offersKnead := func() bool {
		t.Helper()
		options, err := c.AvailableActions(player)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range options {
			if o.Action == ActionWork {
				return true
			}
		}
		return false
	}
	if offersKnead() {
		t.Fatal("kneading offered away from the prep bench")
	}
	if r := submitUnchanged(t, c, player, knead); r.Code != "action_unavailable" {
		t.Fatal("player kneaded from the street", r)
	}
	walkInTo(t, c, player, c.town.PrepCell)
	if c.town.Entities[player].Placement.Cell != c.town.PrepCell {
		t.Fatal("player not at prep")
	}
	if !offersKnead() {
		t.Fatal("kneading not offered at the prep bench")
	}
	// A knead on town time is a long action (long_action.go); a beginner's
	// dough comes out dense, and the first knead of the hour is practice.
	results := runLong(t, c, player, ActionWork, ActionArgs{})
	if !strings.Contains(results[0].Message, "dense") {
		t.Fatal("first knead", results[0])
	}
	if kneads := c.town.Entities[player].MakingSessions; kneads != 1 {
		t.Fatal("the knead counted", kneads, "times")
	}
	moveTo(c.town, baker, Placement{Cell: c.town.PrepCell})
	results = runLong(t, c, baker, ActionWork, ActionArgs{})
	if !matchesGrade(c.town, baker, c.town.making(), results[0].Message) {
		t.Fatal("baker knead", results[0])
	}
}
