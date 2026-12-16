// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// One command takes the player from the open street door into the room.
func TestEnterTheTownFromTheStreet(t *testing.T) {
	retiredWithTheCorner(t)
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	run := func(path, input string, fail bool) string {
		t.Helper()
		var out, diag bytes.Buffer
		code := runTown([]string{"-db", path, "-batch", "visit", "-play", "-seed", "42"}, strings.NewReader(input), &out, &diag)
		if (!fail && code != 0) || (fail && (code != 1 || !strings.Contains(diag.String(), "interrupted entry"))) {
			t.Fatalf("exit %d: %s", code, diag.String())
		}
		return out.String()
	}
	head := func(path string) storage.ReplayReport {
		t.Helper()
		r, err := storage.Replay(path, scope, 0)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	const enter = "open the painted door\nenter the bakery\n"
	entered, walked, interrupted := filepath.Join(t.TempDir(), "entered.sqlite"), filepath.Join(t.TempDir(), "walked.sqlite"), filepath.Join(t.TempDir(), "interrupted.sqlite")
	for _, path := range []string{entered, walked, interrupted} {
		run(path, "", false)
		if _, err := storage.SaveCheckpoint(path, scope); err != nil {
			t.Fatal(err)
		}
	}
	out := run(entered, enter+"look\n", false)
	if strings.Count(out, "You enter the bakery.") != 1 || strings.Contains(out, "You reach the bakery doorway.") ||
		strings.Count(out, "You walk toward the bakery.") != 1 || !strings.Contains(out, "You are in the bakery.") {
		t.Fatal(out)
	}
	run(walked, "open the painted door\neast\neast\n", false)
	if a, b := head(entered), head(walked); a.Tick != 3 || b.Tick != a.Tick {
		t.Fatalf("entering took %d turns, walking %d", a.Tick, b.Tick)
	}
	if journal := run(entered, "journal\n", false); strings.Count(journal, "I walked toward the bakery.") != 1 {
		t.Fatal(journal)
	}

	db, err := sql.Open("sqlite", interrupted)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`CREATE TRIGGER fail_enter BEFORE INSERT ON request_receipt WHEN NEW.request='visit/3' BEGIN SELECT RAISE(FAIL,'interrupted entry'); END`); err != nil {
		t.Fatal(err)
	}
	run(interrupted, enter, true)
	if got := head(interrupted); got.Tick != 2 {
		t.Fatalf("wanted the doorway step committed: %+v", got)
	}
	if _, err = db.Exec("DROP TRIGGER fail_enter"); err != nil {
		t.Fatal(err)
	}
	if out := run(interrupted, enter+"look\n", false); !strings.Contains(out, "You are in the bakery.") || head(interrupted).Tick != 3 {
		t.Fatal("resumed entry diverged", out)
	}
	if out := run(interrupted, enter+"enter\n", false); !strings.Contains(out, "already completed") || !strings.Contains(out, "already inside the bakery") || head(interrupted).Tick != 3 {
		t.Fatal(out)
	}
}
