// SPDX-License-Identifier: GPL-3.0-or-later
package storage_test

import (
	"bytes"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func TestTownExaminationAcrossRestart(t *testing.T) {
	scenario(t)
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	path := filepath.Join(t.TempDir(), "examine.sqlite")
	if _, err := storage.OpenTownSceneWithSetup(path, scope, 42, "town/player", simulation.TownSetup{Practice: true}); err != nil {
		t.Fatal(err)
	}
	play := newAcceptancePlayer(t, "examine")
	door, holder, utensil := startingNames(t, path, scope)
	start := checkpointAtHead(t, path, scope)
	if out := play(path, "look\nactions all\nexamine "+utensil+"\n", ""); !strings.Contains(out, "  examine the "+door+"\n") ||
		strings.Contains(out, utensil) || !strings.Contains(out, "You can't see that here.") || checkpointAtHead(t, path, scope) != start {
		t.Fatal(out)
	}
	atCrate := "examine door\ne\nwalk to " + holder + "\nexamine " + holder + "\n"
	out := play(path, atCrate, "")
	if !strings.Contains(out, "You find the "+door+" closed, the brass worn bright around the latch.") ||
		!strings.Contains(out, "The "+door+" is now open.") || !strings.Contains(out, "You find the "+holder+" closed, its hinges freshly oiled.") ||
		strings.Contains(out, utensil) {
		t.Fatal(out)
	}
	opened := atCrate + "open it\n"
	play(path, opened, "")
	before := checkpointAtHead(t, path, scope)
	town, history := townBytes(t, path, scope), inspectScope(t, path, scope)
	execSQL(t, path, "CREATE TRIGGER fail_examine BEFORE INSERT ON request_receipt BEGIN SELECT RAISE(FAIL,'interrupted examination'); END")
	play(path, opened+"examine it\n", "interrupted examination")
	if !bytes.Equal(town, townBytes(t, path, scope)) || !reflect.DeepEqual(history, inspectScope(t, path, scope)) {
		t.Fatal("interruption changed the town, clock or saved observations")
	}
	execSQL(t, path, "DROP TRIGGER fail_examine")
	visit := opened + "examine it\nexamine " + utensil + "\ntake it\nexamine " + holder + "\njournal\n"
	out = play(path, visit, "")
	full := "I found the " + holder + " open with the " + utensil + " inside, its hinges freshly oiled."
	empty := "I found the " + holder + " open with nothing visible inside, its hinges freshly oiled."
	if strings.Count(out, full) != 1 || strings.Count(out, empty) != 1 || strings.Index(out, full) > strings.Index(out, empty) ||
		!strings.Contains(out, "I found the "+utensil+" in the "+holder+", its handle worn smooth from use.") {
		t.Fatal(out)
	}
	head := checkpointAtHead(t, path, scope)
	if retry := play(path, visit, ""); strings.Count(retry, "already completed") != 9 || strings.Count(retry, full) != 1 ||
		checkpointAtHead(t, path, scope) != head {
		t.Fatal(retry)
	}
	for _, from := range []uint64{start.Sequence, before.Sequence} {
		if replay, err := storage.Replay(path, scope, from); err != nil || replay != head || replay.Tick != 9 {
			t.Fatal(replay, err)
		}
	}
	t.Logf("replay from %d and %d reached tick %d, sequence %d, sha256 %s", start.Sequence, before.Sequence, head.Tick, head.Sequence, head.Hash)
}
