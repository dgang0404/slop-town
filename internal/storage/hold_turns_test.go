// SPDX-License-Identifier: GPL-3.0-or-later
package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

const holdPlayer = "town/player"

var holdScope = simulation.Scope{WorldID: "town", TimelineID: "main"}

func newHoldSave(t *testing.T, seed int64) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "town.sqlite")
	if _, err := OpenTownScene(path, holdScope, seed, holdPlayer); err != nil {
		t.Fatal(err)
	}
	return path
}

func holdTurn(t *testing.T, path, request string, action simulation.ActionKind, args simulation.ActionArgs) simulation.Turn {
	t.Helper()
	turn, err := SubmitTownTurn(path, holdScope, holdPlayer, simulation.Proposal{Scope: holdScope, Version: 1, RequestID: request, Action: action, Args: args}, nil)
	if err != nil {
		t.Fatal(request, err)
	}
	return turn
}

// stored is everything a save holds, for comparing two.
func stored(t *testing.T, path string) map[string][]string {
	t.Helper()
	db, err := openDB(path, true) // What's on disk now, whoever is holding turns.
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	all := map[string][]string{}
	for table, query := range map[string]string{
		"state":    "SELECT CAST(clock AS TEXT)||last_sequence||CAST(town AS TEXT) FROM timeline_state",
		"events":   "SELECT seq||CAST(event AS TEXT) FROM timeline_event ORDER BY seq",
		"receipts": "SELECT actor||request||CAST(receipt AS TEXT) FROM request_receipt ORDER BY request",
		"people":   "SELECT id||name||location_id||x||','||y||holder_id FROM person ORDER BY id",
		"items":    "SELECT id||name||location_id||x||','||y||holder_id FROM item ORDER BY id",
		"places":   "SELECT id||kind FROM location ORDER BY id",
	} {
		rows, err := db.Query(query)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			all[table] = append(all[table], line)
		}
		rows.Close()
	}
	return all
}

// A day of commands leaves the same save whether a long command's turns are
// written together, one by one, or with the whole town read back for each;
// and the save replays to what it holds.
func TestTurnsWrittenTogetherAreTheSameSave(t *testing.T) {
	play := func(hold, forget bool) (string, uint64) {
		path := newHoldSave(t, 12)
		start, err := SaveCheckpoint(path, holdScope)
		if err != nil {
			t.Fatal(err)
		}
		command := func(name string, action simulation.ActionKind, args simulation.ActionArgs) {
			release := func() error { return nil }
			if hold {
				release = HoldTurns(path)
			}
			for n := 0; ; n++ {
				if forget {
					keep(nil)
				}
				turn := holdTurn(t, path, fmt.Sprint(name, "-", n), action, args)
				if !turn.ContinueWalk {
					break
				}
				if args.Minutes > 0 {
					args.Minutes--
				}
			}
			if h := heldFor(path); h.waiting(holdScope) {
				t.Fatal(name, "ended with turns unwritten")
			}
			if err := release(); err != nil {
				t.Fatal(name, err)
			}
		}
		command("down", simulation.ActionGoOut, simulation.ActionArgs{})
		command("out", simulation.ActionGoOut, simulation.ActionArgs{})
		command("morning", simulation.ActionWait, simulation.ActionArgs{Minutes: 90})
		command("refused", simulation.ActionMove, simulation.ActionArgs{Direction: "sideways"})
		for i, d := range []simulation.Direction{simulation.North, simulation.East, simulation.South, simulation.West} {
			command(fmt.Sprint("step-", i), simulation.ActionMove, simulation.ActionArgs{Direction: d})
		}
		options, err := TownActions(path, holdScope, holdPlayer)
		if err != nil {
			t.Fatal(err)
		}
		for i, o := range options {
			if o.Args == (simulation.ActionArgs{}) && i < 12 {
				command(fmt.Sprint("option-", i), o.Action, o.Args)
			}
		}
		command("later", simulation.ActionWait, simulation.ActionArgs{Minutes: 120})
		command("home", simulation.ActionGoHome, simulation.ActionArgs{})
		return path, start.Sequence
	}
	plain, _ := play(false, true)
	want := stored(t, plain)
	if len(want["receipts"]) < 100 {
		t.Fatal("hardly a day:", len(want["receipts"]), "turns")
	}
	for _, hold := range []bool{false, true} {
		path, from := play(hold, false)
		got := stored(t, path)
		for table := range want {
			if !reflect.DeepEqual(got[table], want[table]) {
				t.Errorf("held %v: %s differ from a save written turn by turn", hold, table)
			}
		}
		if _, err := Replay(path, holdScope, from); err != nil {
			t.Error("held", hold, err)
		}
	}
}

// Turns waiting to be written are there for anything that reads the save,
// and for a request sent twice.
func TestReadersSeeHeldTurns(t *testing.T) {
	path := newHoldSave(t, 7)
	release := HoldTurns(path)
	first := holdTurn(t, path, "a", simulation.ActionWait, simulation.ActionArgs{Minutes: 30})
	if !first.ContinueWalk || !heldFor(path).waiting(holdScope) {
		t.Fatal("a wait's first minute wasn't held")
	}
	if n := len(stored(t, path)["receipts"]); n != 0 {
		t.Fatal("written already:", n)
	}
	if again := holdTurn(t, path, "a", simulation.ActionWait, simulation.ActionArgs{Minutes: 30}); !again.Repeated {
		t.Fatal("a repeated request took another turn")
	}
	holdTurn(t, path, "b", simulation.ActionWait, simulation.ActionArgs{Minutes: 29})
	holdTurn(t, path, "c", simulation.ActionWait, simulation.ActionArgs{Minutes: 28})
	events, err := TownEvents(path, holdScope, 0)
	if err != nil || len(events) == 0 || events[len(events)-1].RequestID != "c" {
		t.Fatal("a reader missed held turns", err, len(events))
	}
	holdTurn(t, path, "d", simulation.ActionWait, simulation.ActionArgs{Minutes: 27})
	if err := release(); err != nil {
		t.Fatal(err)
	}
	if n := len(stored(t, path)["receipts"]); n != 4 {
		t.Fatal("released with turns missing:", n)
	}
}

// What's kept in memory never stands in for a save that says otherwise.
func TestASaveChangedElsewhereIsReadAgain(t *testing.T) {
	path := newHoldSave(t, 7)
	copied := filepath.Join(t.TempDir(), "before.sqlite")
	holdTurn(t, path, "one", simulation.ActionWait, simulation.ActionArgs{})
	if err := CopySave(path, copied); err != nil {
		t.Fatal(err)
	}
	holdTurn(t, path, "two", simulation.ActionWait, simulation.ActionArgs{})
	data, err := os.ReadFile(copied)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil { // Another file put in its place.
		t.Fatal(err)
	}
	if turn := holdTurn(t, path, "two", simulation.ActionWait, simulation.ActionArgs{}); turn.Repeated {
		t.Fatal("the turn before the swap was remembered")
	}
	if n := len(stored(t, path)["receipts"]); n != 2 {
		t.Fatal("turns in the swapped save:", n)
	}

	release := HoldTurns(path)
	holdTurn(t, path, "three", simulation.ActionWait, simulation.ActionArgs{Minutes: 30})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := release(); err == nil || !strings.Contains(err.Error(), "another program") {
		t.Fatal("held turns were written over a save that had changed:", err)
	}
	if n := len(stored(t, path)["receipts"]); n != 1 {
		t.Fatal("the other program's save was touched:", n)
	}

	db, err := openDB(path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("UPDATE timeline_state SET town=CAST(replace(CAST(town AS TEXT),'\"town\"','\"spoilt\"') AS BLOB)"); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadTown(path, holdScope); err == nil {
		t.Fatal("a damaged save was opened from memory")
	}
}
