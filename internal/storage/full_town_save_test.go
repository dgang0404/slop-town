// SPDX-License-Identifier: GPL-3.0-or-later
package storage_test

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// newAcceptancePlayer builds the terminal once and returns a function that
// plays a transcript against a save, in one batch of retryable requests.
// With wantFailure, the play must stop on a failed save saying so.
func newAcceptancePlayer(t *testing.T, batch string) func(path, transcript, wantFailure string) string {
	t.Helper()
	runner := filepath.Join(t.TempDir(), "sloptown.exe")
	if out, err := exec.Command("go", "build", "-mod=readonly", "-o", runner, "../../cmd/sloptown").CombinedOutput(); err != nil {
		t.Fatalf("build runner: %v: %s", err, out)
	}
	return func(path, transcript, wantFailure string) string {
		t.Helper()
		cmd := exec.Command(runner, "town", "-db", path, "-play", "-batch", batch)
		cmd.Stdin = strings.NewReader(transcript)
		out, err := cmd.CombinedOutput()
		if wantFailure == "" {
			if err != nil {
				t.Fatalf("play: %v: %s", err, out)
			}
		} else {
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || !strings.Contains(string(out), wantFailure) {
				t.Fatalf("expected save failure %q, got %v: %s", wantFailure, err, out)
			}
		}
		return string(out)
	}
}

// A full town's save survives what saving must: a move whose save fails is
// not kept, the same batch retried after a restart carries on from where the
// save stood, and replaying from any checkpoint ends at the saved head.
// This stands for the practice games' save tests, one per feature, which
// went with the practice games (docs/plans/full-town-cleanup.md): a full
// town saves everything as one snapshot.
func TestAFullTownSurvivesAFailedSaveARestartAndAReplay(t *testing.T) {
	scenario(t)
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	path := filepath.Join(t.TempDir(), "village.sqlite")
	if _, err := storage.OpenTownSceneWithSetup(path, scope, 42, "town/player", villageSetup("")); err != nil {
		t.Fatal(err)
	}
	start := checkpointAtHead(t, path, scope)
	walk := "open painted door\ne\nwait\nwait\nlisten\nw\nwait\n"

	// The save fails partway: nothing past the last good save is kept.
	play := newAcceptancePlayer(t, "day")
	// Three moves save, then the fourth fails.
	execSQL(t, path, "CREATE TABLE receipts_before AS SELECT count(*) AS n FROM request_receipt")
	execSQL(t, path, "CREATE TRIGGER fail_save BEFORE INSERT ON request_receipt WHEN (SELECT count(*) FROM request_receipt) >= (SELECT n FROM receipts_before) + 3 BEGIN SELECT RAISE(FAIL,'interrupted save'); END")
	play(path, walk, "interrupted save")
	execSQL(t, path, "DROP TRIGGER fail_save")
	execSQL(t, path, "DROP TABLE receipts_before")
	before := checkpointAtHead(t, path, scope)
	if before.Sequence <= start.Sequence {
		t.Fatal("nothing was saved before the failure", start, before)
	}

	// The same batch, after a restart, carries on and finishes.
	out := play(path, walk, "")
	head := checkpointAtHead(t, path, scope)
	if head.Sequence <= before.Sequence || head.Tick <= before.Tick {
		t.Fatal("the retry didn't carry on", before, head, out)
	}

	// Retrying the finished batch changes nothing.
	play(path, walk, "")
	if again := checkpointAtHead(t, path, scope); again != head {
		t.Fatal("a repeated batch changed the save", head, again)
	}

	// Replaying from either checkpoint ends at the saved head.
	for _, from := range []storage.ReplayReport{start, before} {
		if result, err := storage.Replay(path, scope, from.Sequence); err != nil || result != head {
			t.Fatal(from.Sequence, result, err)
		}
	}

	// A fresh look at the save after all that is the same town.
	scene, err := storage.OpenTownScene(path, scope, 42, "town/player")
	if err != nil || scene.Observation.ObserverID != "town/player" {
		t.Fatal(scene.Observation.ObserverID, err)
	}
	t.Logf("from %d and %d: tick %d, sequence %d, sha256 %s", start.Sequence, before.Sequence, head.Tick, head.Sequence, head.Hash)
}
