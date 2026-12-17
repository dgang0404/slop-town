// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func TestWitnessedSpoonTransferIsToldOnce(t *testing.T) {
	spoon := simulation.ObservedTarget{Ref: "town/workplace-1/tool", Name: "wooden spoon"}
	crate := simulation.ObservedTarget{Ref: "town/workplace-1/supplies", Name: "crate"}
	baker := simulation.ObservedTarget{Ref: "town/townsfolk-1", Name: "baker"}
	inCrate := simulation.Scene{
		Observation: simulation.Observation{Targets: []simulation.ObservedTarget{spoon}},
		Details:     map[string]simulation.VisibleDetail{spoon.Ref: {Label: spoon.Name, Holder: crate.Ref, Location: "in the crate"}},
	}
	held := simulation.Scene{Witnessed: []simulation.WitnessedAction{{Actor: baker, Action: simulation.ActionTake, Target: spoon}}}
	n := turnNarrator{previous: inCrate, style: "story"}
	inCrate.Witnessed = []simulation.WitnessedAction{{Actor: baker, Action: simulation.ActionPut, Target: spoon, Container: crate}}
	var live, book bytes.Buffer
	var entries []simulation.JournalEntry
	for _, scene := range []simulation.Scene{held, inCrate} {
		cmd := townCommand{Proposal: simulation.Proposal{Action: simulation.ActionWait}}
		n.write(&live, cmd, simulation.Turn{Result: simulation.Result{Message: "You wait."}, Scene: scene})
		entries = append(entries, simulation.JournalEntry{Action: simulation.ActionWait, Witnessed: scene.Witnessed})
	}
	if got := strings.TrimSpace(live.String()); got != "The baker takes the wooden spoon.\n\nThe baker puts the wooden spoon in the crate." {
		t.Fatal(got)
	}
	if err := writeJournal(&book, entries, nil); err != nil || !strings.HasSuffix(book.String(),
		"I saw the baker take the wooden spoon.\nI saw the baker put the wooden spoon in the crate.\n") {
		t.Fatal(&book, err)
	}
}

func TestNarrationChoiceAcrossReplay(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	const route = "go into the bakery\nwalk to the cupboard\nopen cupboard\ntake {tool}\nput it in cupboard\nwait\nlook\n" // On the workplace's own floor (workplace_floor.go).
	play := func(path, input string, flags ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		args := append([]string{"-play", "-batch", "visit", "-db", path}, flags...)
		if code := runTown(args, strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		return out.String()
	}
	var baseline storage.ReplayReport
	var receipts []*simulation.Receipt
	for _, mode := range []string{"brief", "story", "switch"} {
		path := filepath.Join(t.TempDir(), "town.sqlite")
		play(path, "quit\n")
		if _, err := storage.SaveCheckpoint(path, scope); err != nil {
			t.Fatal(err)
		}
		tool := workplaceTool(t, path) // The bakery's own tool, by the seed (furnishings.sql).
		route := strings.ReplaceAll(route, "{tool}", tool)
		input := route
		var flags []string
		switch mode {
		case "story":
			flags = []string{"-narration", "story"}
		case "switch":
			input = strings.Replace(input, "open cupboard", "narration story\nnarration typo\nnarration\nopen cupboard", 1)
			input = strings.Replace(input, "put it", "narration brief\nput it", 1)
		}
		out := play(path, input, flags...)
		if strings.Count(out, "@") != 2 || strings.ContainsRune(out, '\x1b') || !strings.Contains(out, "\nYou wait.\n") {
			t.Fatal(out)
		}
		if mode == "brief" && !strings.Contains(out, "Inside lie a recipe book, a sack of flour, and a "+tool+".") ||
			mode != "brief" && !strings.Contains(out, "You open the cupboard and find a recipe book, a sack of flour, and a "+tool+" inside.\n\nYou pick up the "+tool+" you saw in the cupboard.") ||
			mode == "story" && !regexp.MustCompile(`You enter the bakery\. [^\n]*You see a bakery (tele)?phone to the southeast\. You see a closed cupboard to the northeast\.`).MatchString(out) ||
			mode == "switch" && !strings.Contains(out, "Narration is story. Choose narration brief or narration story.") {
			t.Fatal(out)
		}
		if retry := play(path, "narration\n"+route); strings.Count(retry, "already completed") != 6 ||
			!strings.Contains(retry, "Narration is brief.") || strings.Contains(retry, "Inside lies") {
			t.Fatal(retry)
		}
		head, err := storage.Replay(path, scope, 0)
		if err != nil || head.Tick != 9 { // The townsfolk add their own events, so only the minutes are fixed: from the workplace's doorstep the walks in and to the cupboard take three.
			t.Fatalf("%s: %+v, %v", mode, head, err)
		}
		var saved []*simulation.Receipt
		for i := 1; i <= 6; i++ {
			r, err := storage.TownReceipt(path, scope, "town/player", fmt.Sprintf("visit/%d", i))
			if err != nil || r == nil {
				t.Fatalf("receipt %d: %v", i, err)
			}
			saved = append(saved, r)
		}
		if mode == "brief" {
			baseline, receipts = head, saved
		} else if head != baseline || !reflect.DeepEqual(saved, receipts) {
			t.Fatalf("%s changed the saved visit: %+v, want %+v", mode, head, baseline)
		}
	}
}

func TestInvalidNarrationFlag(t *testing.T) {
	for _, args := range [][]string{{"-play", "-narration", "typo"}, {"-narration", "story", "wait"}} {
		path := filepath.Join(t.TempDir(), "town.sqlite")
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-db", path}, args...), strings.NewReader(""), &out, &diag); code != 2 || out.Len() != 0 || diag.Len() == 0 {
			t.Fatalf("%v: exit %d, %s, %s", args, code, &out, &diag)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("invalid flags touched the save: %v", err)
		}
	}
}

func TestStoryGroupsVisibleContentsOfSelectedCrate(t *testing.T) {
	// A second crate with the same name can become visible on this turn too.
	// Only the selected crate's newly visible contents belong in the opening sentence.
	objects := []simulation.ObservedTarget{
		{Ref: "first", Name: "crate"}, {Ref: "second", Name: "crate"},
		{Ref: "apple", Name: "apple"}, {Ref: "spoon", Name: "wooden spoon"}, {Ref: "cup", Name: "cup"},
	}
	prior := simulation.Scene{
		Observation: simulation.Observation{ObserverID: "player", Targets: objects[:1]},
		Details:     map[string]simulation.VisibleDetail{"first": {Label: "closed crate", State: "closed"}},
	}
	current := simulation.Scene{
		Observation: simulation.Observation{ObserverID: "player", Targets: objects},
		Details: map[string]simulation.VisibleDetail{
			"first": {Label: "open crate", State: "open"}, "second": {Label: "open crate", Location: "here"},
			"apple": {Label: "apple", Holder: "first"}, "spoon": {Label: "wooden spoon", Holder: "first"},
			"cup": {Label: "cup", Holder: "second", Location: "in the crate"},
		},
	}
	var out bytes.Buffer
	n := turnNarrator{style: "story", previous: prior, bold: true}
	current.ActionTarget = "first"
	turn := simulation.Turn{Result: simulation.Result{Message: "You open the crate."}, Scene: current}
	n.write(&out, townCommand{Proposal: simulation.Proposal{Action: simulation.ActionOpen}}, turn)
	if !strings.HasPrefix(out.String(), "\nYou open the crate and find \x1b[1man apple\x1b[0m and \x1b[1ma wooden spoon\x1b[0m inside.") ||
		!strings.Contains(out.String(), "You see \x1b[1mthe cup\x1b[0m in the crate.") {
		t.Fatal(&out)
	}
}

func TestNarrateReplacedSpoonByReference(t *testing.T) {
	spoon := func(ref, location string) simulation.Scene {
		return simulation.Scene{
			Observation: simulation.Observation{ObserverID: "player", Targets: []simulation.ObservedTarget{{Ref: ref, Name: "wooden spoon"}}},
			Details:     map[string]simulation.VisibleDetail{ref: {Label: "wooden spoon", Location: location}},
		}
	}
	n := turnNarrator{previous: spoon("first", "here"), bold: true}
	turn := simulation.Turn{Result: simulation.Result{Message: "You wait."}, Scene: spoon("second", "to the north")}
	var out bytes.Buffer
	n.write(&out, townCommand{Proposal: simulation.Proposal{Action: simulation.ActionWait}}, turn)
	const want = "\nYou see \x1b[1mthe wooden spoon\x1b[0m to the north.\n" // A thing gone from sight isn't told.
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

// Someone you were watching who walks out of view while you stay is told;
// coming into view where you are, they're noticed (owner request, 2
// December 2026).
func TestPeopleComeAndGoFromSight(t *testing.T) {
	scene := func(cell int, people map[string]string) simulation.Scene {
		s := simulation.Scene{Observation: simulation.Observation{ObserverID: "player"}, Details: map[string]simulation.VisibleDetail{}}
		s.Self.Cell = simulation.CellPosition{FloorID: "street", X: cell}
		for ref, name := range people {
			s.Targets = append(s.Targets, simulation.ObservedTarget{Ref: ref, Name: name})
			s.Details[ref] = simulation.VisibleDetail{Label: name, State: "standing", Location: "to the south"}
		}
		return s
	}
	wait := townCommand{Proposal: simulation.Proposal{Action: simulation.ActionWait}}
	var out bytes.Buffer
	n := turnNarrator{previous: scene(1, map[string]string{"a": "Saffron Fischer"})}
	n.write(&out, wait, simulation.Turn{Result: simulation.Result{Message: "You wait."}, Scene: scene(1, map[string]string{"b": "Bramble Oakhollow"})})
	if got := out.String(); !strings.Contains(got, "You notice Bramble Oakhollow to the south.") || !strings.Contains(got, "Saffron Fischer goes out of sight.") {
		t.Fatal(got)
	}
	out.Reset()
	n = turnNarrator{previous: scene(1, map[string]string{"a": "Saffron Fischer"})}
	n.write(&out, townCommand{Proposal: simulation.Proposal{Action: simulation.ActionMove}}, simulation.Turn{Result: simulation.Result{Message: "One step east."}, Scene: scene(2, nil)})
	if got := out.String(); strings.Contains(got, "Saffron") {
		t.Fatal("your own step left someone behind, and it was told:", got)
	}
}

// workplaceTool is the name of the workplace's tool in a saved game: a
// rolling pin, a scraper or a peel at a bakery, as the seed picks.
func workplaceTool(t *testing.T, path string) string {
	t.Helper()
	db := openBakeDB(t, path)
	defer db.Close()
	var save struct {
		Town simulation.Town `json:"town"`
	}
	loadBakeSave(t, db, &save)
	tool := save.Town.Entities[save.Town.InteriorID+"/tool"].Name
	if tool == "" {
		t.Fatal("no workplace tool")
	}
	return tool
}
