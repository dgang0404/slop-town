// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// A worker at the shopfront introduces themselves to a stranger standing
// there: the player, if they wait at the shopfront inside the door, and
// nobody on the street outside. The introduction goes one way: the worker
// doesn't learn the player's name from it.
func TestShopfrontIntroduction(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	for _, inside := range []bool{false, true} {
		c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		workers := []string{workerID(t, c.town, 0), workerID(t, c.town, 1)}
		if inside {
			moveTo(c.town, player, Placement{Cell: c.town.frontCell()}) // workplace_floor.go
		}
		for tick := 1; tick <= 4; tick++ {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint(tick), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		met := 0
		for _, w := range workers {
			if c.town.recognizes(player, w) {
				met++
				if c.town.recognizes(w, player) {
					t.Fatal("the introduction went both ways", w)
				}
				if view, err := c.Observe(player); err != nil || !strings.Contains(view.Text, "You recognize "+c.town.Entities[w].Name) && !strings.Contains(view.Text, "from their introduction") {
					t.Fatal(view, err)
				}
			}
		}
		if (met > 0) != inside {
			t.Fatalf("player at the shopfront=%t, met %d workers", inside, met)
		}
	}
}

// The player introduces themselves to someone beside them. Someone else out
// of sight misses it, and they don't learn the other's name in return
// unless that one chooses to answer on a turn of their own.
func TestDirectedIntroduction(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	baker, porter := workerID(t, c.town, 0), workerID(t, c.town, 1)
	intro := spatialProposal(c, "hello", ActionIntroduce, ActionArgs{Target: porter})
	for _, target := range []string{porter, baker, player, c.town.workplaceDoorID()} {
		bad := intro
		bad.Args.Target = target
		if r := submitUnchanged(t, c, player, bad); r.Status != "rejected" {
			t.Fatal(r)
		}
	}
	if r := c.Submit(player, spatialProposal(c, "wait", ActionWait, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
	// The porter steps out beside the player; the baker stays at work inside.
	moveTo(c.town, porter, c.town.Entities[player].Placement)
	moveTo(c.town, baker, Placement{Cell: c.town.PrepCell})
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
		if n.Action == ActionIntroduce && n.Subject == player {
			notes = append(notes, n)
		}
	}
	if len(notes) != 1 || notes[0].Target != porter || notes[0].Tick != 2 ||
		c.town.recognizes(player, porter) || c.town.recognizes(baker, player) {
		t.Fatal("unexpected familiarity after repeated introduction", notes)
	}
	// The porter can choose to return the introduction on a separate turn.
	moveTo(c.town, porter, c.town.Entities[player].Placement)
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
