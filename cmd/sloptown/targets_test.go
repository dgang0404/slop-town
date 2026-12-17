// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"database/sql"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

// MultiReader reaches this boundary after the terminal has consumed the earlier lines.
type betweenCommands func()

func (f betweenCommands) Read([]byte) (int, error) { f(); return 0, io.EOF }

func TestTownClarification(t *testing.T) {
	path := filepath.Join(t.TempDir(), "choices.sqlite")
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	const player = "town/player"
	if _, err := storage.OpenTown(path, scope, 42, player); err != nil {
		t.Fatal(err)
	}
	// Stock a test scene at tick zero. The original spoon stays behind the closed door.
	b, err := simulation.TownSetup{Town: simulation.TownVillage}.Generate(scope.WorldID, simulation.NewTimeline(42))
	if err != nil {
		t.Fatal(err)
	}
	bakerID := "town/" + b.WorkplacePosts()[0].PersonID // The village's baker, a hired townsperson.
	here := b.Entities[bakerID].Placement               // The scene is staged at work, where the baker stays (workplace_floor.go).
	me := b.Entities[player]
	me.Placement = here
	b.Entities[player] = me
	north := here
	north.Cell.Y--
	for ref, at := range map[string]simulation.Placement{"town/first": north, "town/second": here} {
		b.Entities[ref] = simulation.SpatialEntity{Name: "wooden spoon", Kind: simulation.Item, Portable: true, Placement: at}
	}
	for _, name := range []string{"flour box", "tea box"} {
		b.Entities["town/"+name] = simulation.SpatialEntity{Name: name, Kind: simulation.Container, Open: true, Placement: here}
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("UPDATE timeline_state SET town=? WHERE world=? AND timeline=?", data, scope.WorldID, scope.TimelineID); err != nil {
		t.Fatal(err)
	}
	initial, err := storage.SaveCheckpoint(path, scope)
	if err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	play := func(input io.Reader) string {
		t.Helper()
		out.Reset()
		diag.Reset()
		if code := runTown([]string{"-play", "-db", path}, input, &out, &diag); code != 0 {
			t.Fatalf("session exited %d: %s", code, &diag)
		}
		return out.String()
	}
	replay := func() storage.ReplayReport {
		t.Helper()
		head, err := storage.Replay(path, scope, 0)
		if err != nil {
			t.Fatal(err)
		}
		return head
	}
	const choices = "1. wooden spoon to the north\n  2. wooden spoon here"
	if out := play(strings.NewReader("walk to spoon\n1\n")); !strings.Contains(out, choices) || !strings.Contains(out, "already within reach") || strings.Contains(out, "3. wooden spoon") || replay() != initial {
		t.Fatalf("walk selected an unknown spoon or spent time: %s", out)
	}
	s := play(strings.NewReader("actions all\ntake it\ntake spoon\n0\njournal\nnarration story\nlook\ncancel\ntake spoon\nquit\n"))
	if !strings.Contains(s, "I haven't recorded anything yet.") || !strings.Contains(s, "Name the object") || strings.Count(s, choices) != 2 ||
		strings.Count(s, "  take the wooden spoon\n") != 1 || strings.Contains(s, "3. wooden spoon") ||
		strings.Contains(s, "town/") || !strings.Contains(s, "Narration is story.") || !strings.Contains(s, "Cancelled.") ||
		replay() != initial {
		t.Fatalf("unexpected clarification or changed save: %s", s)
	}
	s = play(strings.NewReader("take spoon\n2\nput spoon in box\n2\njournal discoveries spoon\njournal last seen spoon\n2\njournal last seen spoon\njournal discoveries box\ntake it\ndrop it\n"))
	if !strings.Contains(s, "I was in the bakery. I saw a wooden spoon to the north.\nI carried the wooden spoon.\n") {
		t.Fatalf("lookup lost one of two identically named spoons: %s", s)
	}
	if strings.Count(s, "I last saw the wooden spoon to the north.\nI last saw the wooden spoon in the tea box.") != 2 {
		t.Fatalf("last sightings lost the transfer or mixed up the spoons: %s", s)
	}
	if !strings.Contains(s, "Which box") || !strings.Contains(s, "You put the wooden spoon in the tea box.") ||
		strings.Count(s, "You take the wooden spoon.") != 2 || replay().Tick != 4 {
		t.Fatalf("two-noun clarification or pronoun failed: %s", s)
	}
	bakerActs := func(request string, action simulation.ActionKind, ref string) {
		t.Helper()
		r, _, err := storage.SubmitTown(path, scope, bakerID, simulation.Proposal{
			Scope: scope, Version: 1, RequestID: request, Action: action, Args: simulation.ActionArgs{Target: ref},
		})
		if err != nil || r.Status != "accepted" {
			t.Fatalf("baker could not %s spoon: %+v, %v", action, r, err)
		}
	}
	// While the numbered choices are on screen, the baker takes the first
	// spoon. Number 1 must never be rebound to the remaining visible spoon.
	input := io.MultiReader(strings.NewReader("take spoon\n"), betweenCommands(func() {
		if !strings.Contains(out.String(), choices) {
			t.Fatalf("expected choices before the scene changed: %s", &out)
		}
		bakerActs("take-first", simulation.ActionTake, "town/first")
	}), strings.NewReader("1\ndrop it\n"))
	s = play(input)
	if !strings.Contains(s, "You can't see that from here.") || !strings.Contains(s, "Name the object") ||
		replay().Tick != 5 {
		t.Fatalf("stale selection changed state or focus: %s", s)
	}
	s = play(io.MultiReader(strings.NewReader("take spoon\ndrop it\n"), betweenCommands(func() {
		bakerActs("take-second", simulation.ActionTake, "town/second")
		bakerActs("drop-first", simulation.ActionDrop, "town/first")
	}), strings.NewReader("take it\n")))
	if !strings.Contains(s, "You can't see that from here.") || replay().Tick != 9 {
		t.Fatalf("pronoun followed a different spoon: %s", s)
	}
}
