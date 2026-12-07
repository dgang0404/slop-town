// SPDX-License-Identifier: GPL-3.0-or-later
package storage_test

import (
	"bytes"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func TestPersonalityChoicesAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "break.sqlite")
	s := simulation.Scope{WorldID: "town", TimelineID: "main"}
	const player = "town/player"
	if _, err := storage.OpenTownSceneWithSetup(path, s, 42, player, simulation.TownSetup{Resident: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.SaveCheckpoint(path, s); err != nil {
		t.Fatal(err)
	}
	for tick := 1; tick <= 13; tick++ {
		p := simulation.Proposal{Scope: s, Version: 1, RequestID: fmt.Sprint(tick), Action: simulation.ActionWait}
		if tick == 10 {
			before, town := inspectScope(t, path, s), townBytes(t, path, s)
			execSQL(t, path, `CREATE TRIGGER interrupt_choice BEFORE INSERT ON timeline_event WHEN NEW.seq=34
				BEGIN SELECT RAISE(FAIL, 'interrupted second decision'); END`)
			r, _, err := storage.SubmitTown(path, s, player, p)
			if err == nil || !strings.Contains(err.Error(), "interrupted second decision") || r.Status == "accepted" {
				t.Fatal("expected the second decision to fail", r, err)
			}
			if !reflect.DeepEqual(before, inspectScope(t, path, s)) || !bytes.Equal(town, townBytes(t, path, s)) {
				t.Fatal("failed turn changed the workers, clock, random streams or history")
			}
			execSQL(t, path, "DROP TRIGGER interrupt_choice")
		}
		r, repeated, err := storage.SubmitTown(path, s, player, p)
		if err != nil || repeated || r.Status != "accepted" {
			t.Fatal(r, err)
		}
		if tick == 10 {
			if !strings.Contains(r.Observation.Text, "You see the porter sitting to the east.") || strings.Contains(r.Observation.Text, "%") {
				t.Fatal(r.Observation.Text)
			}
			if retry, repeated, err := storage.SubmitTown(path, s, player, p); err != nil || !repeated || !reflect.DeepEqual(r, retry) {
				t.Fatal("retry lost original turn", retry, err)
			}
		}
		if tick == 9 || tick == 10 {
			if _, err := storage.SaveCheckpoint(path, s); err != nil {
				t.Fatal(err)
			}
		}
	}
	for role, want := range map[string]int{"baker": 40, "porter": 87} {
		if got, err := storage.TownRestPreference(path, s, "town/"+role); err != nil || got != want {
			t.Fatalf("%s after reopen: got %d, %v", role, got, err)
		}
	}
	for _, from := range []uint64{0, 29, 35} {
		head, err := storage.Replay(path, s, from)
		if err != nil || head.Tick != 13 || head.Sequence != 46 || head.Hash != "e3c4228be44ff89d73b2eac7b7834c068c5347e2d3923fc4152b8831aec5e08b" {
			t.Fatalf("replay from %d: %+v, %v", from, head, err)
		}
	}
}
