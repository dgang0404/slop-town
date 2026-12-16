// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestShopfrontIntroduction(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for _, leave := range []bool{false, true} {
		c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		baker, porter := workerID(t, c.town, 0), workerID(t, c.town, 1)
		for tick := 1; tick <= 4; tick++ {
			p := spatialProposal(c, fmt.Sprint(tick), ActionWait, ActionArgs{})
			if leave && tick <= 2 {
				p.Action, p.Args.Direction = ActionMove, South
			}
			r := c.Submit(player, p)
			if r.Status != "accepted" {
				t.Fatal(r)
			}
			// On tick three the porter reaches the shopfront and introduces
			// themselves to one stranger there: the player, if they stayed,
			// otherwise the baker. Nobody else hears of it.
			if tick == 3 {
				met, other := player, baker
				if leave {
					met, other = baker, player
				}
				if !c.town.recognizes(met, porter) || c.town.recognizes(other, porter) || c.town.recognizes(porter, met) {
					t.Fatalf("the porter's introduction reached the wrong actor (left %t): %+v", leave, r)
				}
				if leave && strings.Contains(r.Message, "introduc") {
					t.Fatalf("the player heard an introduction from down the street: %+v", r)
				}
				if view, err := c.Observe(met); err != nil || !strings.Contains(view.Text, named(c.town, "You recognize the porter from their introduction.")) {
					t.Fatal(view, err)
				}
			}
			// On tick four the baker, at the shopfront too, meets the player
			// only if they're there.
			if tick == 4 && c.town.recognizes(player, baker) != !leave {
				t.Fatalf("player at shopfront=%t, got %+v", !leave, r)
			}
		}
	}
}

func TestDirectedIntroduction(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	baker, porter := workerID(t, c.town, 0), workerID(t, c.town, 1)
	intro := spatialProposal(c, "hello", ActionIntroduce, ActionArgs{Target: porter})
	for _, target := range []string{porter, baker, player, "town/door"} {
		bad := intro
		bad.Args.Target = target
		if r := submitUnchanged(t, c, player, bad); r.Status != "rejected" {
			t.Fatal(r)
		}
	}
	if r := c.Submit(player, spatialProposal(c, "south", ActionMove, ActionArgs{Direction: South})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if view, err := c.Observe(baker); err != nil || view.hasTarget(player) {
		t.Fatal("expected the baker to miss the introduction", view, err)
	}
	options, err := c.AvailableActions(player)
	if err != nil || !slices.Contains(options, ActionOption{ActionIntroduce, ActionArgs{Target: c.town.Entities[porter].Name}}) {
		t.Fatal(options, err)
	}
	if r := c.Submit(player, intro); r.Status != "accepted" {
		t.Fatal(r)
	}
	submitUnchanged(t, c, player, intro)
	// Introducing yourself again to someone who knows you is refused.
	intro.RequestID = "again"
	if r := submitUnchanged(t, c, player, intro); r.Code != "already_in_state" {
		t.Fatal(r)
	}
	var notes []NotebookEntry
	for _, n := range c.town.Notebooks[porter] {
		if n.Action == ActionIntroduce {
			notes = append(notes, n)
		}
	}
	if len(notes) != 1 || notes[0].Subject != player || notes[0].Target != porter || notes[0].Tick != 2 ||
		c.town.recognizes(player, porter) || c.town.recognizes(baker, player) {
		t.Fatal("unexpected familiarity after repeated introduction", notes)
	}
	// The porter can choose to return the introduction on a separate turn.
	back := spatialProposal(c, "reply", ActionIntroduce, ActionArgs{Target: player})
	if r := c.Submit(porter, back); r.Status != "accepted" || !c.town.recognizes(player, porter) {
		t.Fatal(r)
	}
}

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
