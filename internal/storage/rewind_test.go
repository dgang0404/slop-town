// SPDX-License-Identifier: GPL-3.0-or-later
package storage_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// Turning back time in a saved game (internal/simulation/rewind.go): the
// journal no longer tells what was undone, the save reopens where time was
// turned back to, and the timeline still replays from before the deed.
func TestTurnBackTimeSaved(t *testing.T) {
	scenario(t)
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	path := filepath.Join(t.TempDir(), "rewind.sqlite")
	runner := filepath.Join(t.TempDir(), "sloptown")
	if out, err := exec.Command("go", "build", "-mod=readonly", "-o", runner, "../../cmd/sloptown").CombinedOutput(); err != nil {
		t.Fatalf("build runner: %v: %s", err, out)
	}
	run := func(script string, flags ...string) string {
		t.Helper()
		cmd := exec.Command(runner, append([]string{"town", "-play", "-db", path}, flags...)...)
		cmd.Stdin = strings.NewReader(script)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return string(out)
	}
	run("quit\n", "-town", "town", "-seed", "42", "-difficulty", "easy")
	start := checkpointAtHead(t, path, scope)
	// Lina Rossi works in the workplace, and by mid-morning the constable has come in. Waiting inside, nobody
	// passing on the street cuts the waits short.
	out := run("wait until morning\ngo into the workplace\n" + strings.Repeat("wait 30\n", 4) + "walk to lina rossi\nattack lina rossi\nattack lina rossi\nwait 30\nwait 30\nturn back time\n")
	if !strings.Contains(out, "takes hold of your arm") || !strings.Contains(out, "from the shelf. It grows warm in your hand") {
		t.Fatal(out)
	}
	out = run("read the folded note\njournal\n")
	if !strings.Contains(out, "“Time turned back once. I attacked Lina Rossi.”") || strings.Contains(out, "I hit Lina Rossi") ||
		!strings.Contains(out, "time ran back to just before I struck") {
		t.Fatal(out)
	}
	head := checkpointAtHead(t, path, scope)
	if replay, err := storage.Replay(path, scope, start.Sequence); err != nil || replay != head {
		t.Fatal(replay, head, err)
	}
}
