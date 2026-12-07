// SPDX-License-Identifier: GPL-3.0-or-later
package storage_test

import (
	"bytes"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func TestStealthPracticeAcrossRestart(t *testing.T) {
	scenario(t)
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	play := newAcceptancePlayer(t, "practice")
	for _, place := range []string{"drop", "put back"} {
		t.Run(place, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "spoon.sqlite")
			if _, err := storage.OpenTownSceneWithSetup(path, scope, 51, player, simulation.TownSetup{PreviousPracticeStaff: true, Practice: true}); err != nil {
				t.Fatal(err)
			}
			_, holder, utensil := startingNames(t, path, scope)
			opening := "wait\ne\ne\nopen " + holder + "\nwait\ndiscreetly take " + utensil + "\n"
			start := checkpointAtHead(t, path, scope)
			placement := "put " + utensil + " in " + holder
			wantAccount := "The porter told me they saw me take the " + utensil + "."
			wantCredits := []string{"container"}
			if place == "drop" {
				placement = "drop " + utensil
				wantAccount = "The porter told me they saw a hand move near the " + holder + "."
				wantCredits = append(wantCredits, "floor")
			}
			beforePickup := opening + placement + "\n"
			play(path, beforePickup, "")
			before := checkpointAtHead(t, path, scope)
			pickup := beforePickup + "discreetly take " + utensil + "\n"
			if place == "drop" {
				state, history := townBytes(t, path, scope), inspectScope(t, path, scope)
				play(path, "look\nactions\njournal\n", "")
				execSQL(t, path, "CREATE TRIGGER fail_practice BEFORE INSERT ON request_receipt BEGIN SELECT RAISE(FAIL,'interrupted practice'); END")
				play(path, pickup, "interrupted practice")
				if !bytes.Equal(state, townBytes(t, path, scope)) || !reflect.DeepEqual(history, inspectScope(t, path, scope)) {
					t.Fatal("interrupted pickup changed the item, practice, draws, memories or history")
				}
				execSQL(t, path, "DROP TRIGGER fail_practice")
			}
			play(path, pickup, "")
			after := checkpointAtHead(t, path, scope)
			visit := pickup + "put " + utensil + " in " + holder + "\ndiscreetly take " + utensil + "\ntalk to porter\n3\njournal accounts\n"
			out := play(path, visit, "")
			_, account, ok := strings.Cut(out, "Accounts I've heard\n")
			if !ok || !strings.HasSuffix(account, wantAccount+"\n") {
				t.Fatal(out)
			}
			head := checkpointAtHead(t, path, scope)
			retry := play(path, visit, "")
			_, reopened, _ := strings.Cut(retry, "Accounts I've heard\n")
			if reopened != account || strings.Count(retry, "already completed") != 11 {
				t.Fatal(retry)
			}
			var credits []string
			for _, event := range inspectScope(t, path, scope).events {
				if practice := event.Payload.StealthPractice; practice != "" {
					if event.Kind != "item_taken_discreetly" || event.ActorID != player || event.Payload.Target != "town/object-2" {
						t.Fatal(event)
					}
					credits = append(credits, practice)
				}
			}
			if !slices.Equal(wantCredits, credits) {
				t.Fatalf("got practice %v, want %v", credits, wantCredits)
			}
			for _, from := range []uint64{start.Sequence, before.Sequence, after.Sequence} {
				if replay, err := storage.Replay(path, scope, from); err != nil || replay != head || replay.Tick != 11 {
					t.Fatal(replay, err)
				}
			}
			t.Logf("replay from %d, %d and %d reached tick %d, sequence %d, sha256 %s", start.Sequence, before.Sequence, after.Sequence, head.Tick, head.Sequence, head.Hash)
		})
	}
}
