// SPDX-License-Identifier: GPL-3.0-or-later
package storage_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// playVillage makes a village save with a checkpoint at its start, and
// returns a function that plays waits into it until done says stop, or two
// days have gone by.
func playVillage(t *testing.T) (string, simulation.Scope, storage.ReplayReport, func(done func([]simulation.Event) bool)) {
	t.Helper()
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	path := filepath.Join(t.TempDir(), "village.sqlite")
	if _, err := storage.OpenTownSceneWithSetup(path, scope, 42, "town/player", villageSetup("")); err != nil {
		t.Fatal(err)
	}
	start := checkpointAtHead(t, path, scope)
	minute := 0
	return path, scope, start, func(done func([]simulation.Event) bool) {
		t.Helper()
		for stop := minute + 2*24*60; minute < stop; minute++ {
			p := simulation.Proposal{Scope: scope, Version: 1, RequestID: fmt.Sprint("wait-", minute), Action: simulation.ActionWait}
			turn, err := storage.SubmitTownTurn(path, scope, "town/player", p, nil)
			if err != nil || turn.Status != "accepted" {
				t.Fatal(minute, turn.Message, err)
			}
			events, err := storage.TownEvents(path, scope, 0)
			if err != nil {
				t.Fatal(err)
			}
			if done(events) {
				minute++
				return
			}
		}
		t.Fatal("two days went by before it was done")
	}
}

// A replay goes through an event carrying a game, which keeps the game as a
// pointer: replays used to compare events as structs, so the pointers never
// matched and a replay stopped at the first game anyone played.
func TestAReplayGoesThroughAGame(t *testing.T) {
	path, scope, start, play := playVillage(t)
	play(func(events []simulation.Event) bool {
		return slices.ContainsFunc(events, func(e simulation.Event) bool {
			p := e.Payload
			return p.Poker != nil || p.Euchre != nil || p.Bridge != nil || p.Football != nil || p.Cricket != nil || p.Contest != nil || p.Occasion != nil || p.Reading != nil
		})
	})
	head := checkpointAtHead(t, path, scope)
	if result, err := storage.Replay(path, scope, start.Sequence); err != nil || result != head {
		t.Fatal(result, head, err)
	}
}
