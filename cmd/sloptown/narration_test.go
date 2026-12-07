// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func TestReadableTownTranscript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bakery.sqlite")
	play := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-play", "-minute-clock=false"}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("exit %d: %s", code, &diag)
		}
		if strings.ContainsRune(out.String(), '\x1b') {
			t.Fatal("redirected output contains terminal formatting")
		}
		return out.String()
	}
	const route = "open door\ne\ne\nopen cupboard\nwait\nlook\nwait\n"
	saved := play(route, "-db", path, "-batch", "visit")
	if saved != play(route) || strings.Count(saved, "@") != 2 ||
		!strings.Contains(saved, "\nYou open the cupboard. Inside lies a spatula.\n\nYou wait.\nYou are in the bakery.\n") ||
		!strings.HasSuffix(saved, "\n\nYou wait.\n") {
		t.Fatal(saved)
	}
	reopened := play("wait\n", "-db", path, "-batch", "later")
	if strings.Count(reopened, "@") != 1 || strings.Count(reopened, "spatula") != 1 || !strings.HasSuffix(reopened, "\n\nYou wait.\n") {
		t.Fatal(reopened)
	}
	retry := play(route, "-db", path, "-batch", "visit")
	if strings.Count(retry, "already completed") != 6 || strings.Contains(retry, "Inside lies") {
		t.Fatal(retry)
	}
	const loseResidents = "wait\nwait\nwait\nwest\nnorth\nwalk to baker\nlook\n"
	lost := play(loseResidents, "-practice")
	_, last, ok := strings.Cut(lost, "You walk toward the baker.")
	// Your own steps leave people behind without a word: only what you can
	// see is told (owner request, 2 December 2026).
	if !ok || strings.Contains(last, "lose sight") || strings.Contains(last, "out of sight") ||
		strings.Contains(last, "destination") || strings.Count(last, "@") != 1 {
		t.Fatal(lost)
	}
	story := play(loseResidents, "-practice", "-narration", "story")
	_, storyEnd, _ := strings.Cut(story, "You walk toward the baker.")
	if strings.Contains(storyEnd, "lose sight") || strings.Contains(storyEnd, "last seen") {
		t.Fatal(storyEnd)
	}
}

func TestWitnessedSpoonTransferIsToldOnce(t *testing.T) {
	spoon := simulation.ObservedTarget{Ref: "town/object-2", Name: "wooden spoon"}
	crate := simulation.ObservedTarget{Ref: "town/object-1", Name: "crate"}
	baker := simulation.ObservedTarget{Ref: "town/baker", Name: "baker"}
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

func TestNarrationNamesOnlyWitnessedActions(t *testing.T) {
	play := func(input string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown([]string{"-practice", "-minute-clock=false", "-play"}, strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatal(diag.String())
		}
		return out.String()
	}
	shopfront := play(strings.Repeat("wait\n", 12))
	downStreet := play("south\nsouth\n" + strings.Repeat("wait\n", 10))
	if !strings.Contains(shopfront, "The painted door is now open.") || strings.Contains(shopfront, "opens the painted door") {
		t.Fatal("the closed door hid who opened it", shopfront)
	}
	if strings.Count(shopfront, "The baker sits down.") != 1 || strings.Count(shopfront, "The baker's shoulders look relaxed.") != 1 ||
		strings.Contains(downStreet, "The baker sits down.") || strings.Contains(downStreet, "The baker's shoulders look relaxed.") {
		t.Fatal("the two observers had different views of the break", shopfront, downStreet)
	}
}

func TestTerminalMovementKeepsOnlyUsefulFeedback(t *testing.T) {
	for _, tc := range []struct {
		args  []string
		input string
	}{
		{[]string{"-play"}, "open door\ne\ne\nopen cupboard\ne\n"},
		{[]string{"-play", "-narration", "story"}, "open door\ne\ne\nopen cupboard\ne\n"},
		{[]string{"open", "door", "move", "east", "move", "east", "open", "cupboard", "move", "east"}, ""},
	} {
		var out, diag bytes.Buffer
		if code := runTown(tc.args, strings.NewReader(tc.input), &out, &diag); code != 0 {
			t.Fatal(code, &diag)
		}
		s := out.String()
		if strings.Count(s, "You enter the bakery.") != 1 || strings.Contains(s, "You move east.") ||
			strings.Contains(s, "You are in the bakery.") || strings.Contains(s, "cupboard is now open") ||
			strings.Count(s, "spatula") != 1 || !strings.HasSuffix(s, "One step east.\n") {
			t.Fatal(s)
		}
	}
}

func TestOneStepWalkDescribesArrivalOnce(t *testing.T) {
	const input = "west\nwalk to door\njournal\nopen it\n"
	for _, style := range []string{"brief", "story"} {
		var out, diag bytes.Buffer
		if code := runTown([]string{"-play", "-narration", style}, strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatal(code, &diag)
		}
		_, walk, ok := strings.Cut(out.String(), "One step west.\n\n")
		if !ok || !strings.HasPrefix(walk, "You reach the painted door.\nMy journal\n") ||
			!strings.HasSuffix(walk, "I saw the closed painted door to the east.\nI reached the painted door.\n\nYou open the door.\n") {
			t.Fatal(&out)
		}
	}
}

func TestWalkNarrationKeepsWitnessedInterruption(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	const player, crate = "town/player", "town/object-1"
	state := simulation.State{Clock: simulation.NewTimeline(42)}
	town, err := (simulation.TownSetup{PreviousPracticeStaff: true, Difficulty: simulation.Hard, Practice: true}).Generate(scope.WorldID, state.Clock)
	if err != nil {
		t.Fatal(err)
	}
	state.Town = town
	// The residents meet along the visible route to this street corner.
	target := town.Entities[crate]
	target.Placement.Cell.X, target.Placement.Cell.Y = 0, 0
	town.Entities[crate] = target
	initial, err := state.Scene(scope, player)
	if err != nil {
		t.Fatal(err)
	}
	plain, bold := turnNarrator{previous: initial}, turnNarrator{previous: initial, bold: true}
	story := turnNarrator{previous: initial, style: "story"}
	var transcript, styled, passage bytes.Buffer
	var sequence uint64
	move := simulation.Proposal{Action: simulation.ActionMove, Args: simulation.ActionArgs{Direction: simulation.South}}
	walk := simulation.Proposal{Action: simulation.ActionApproach, Args: simulation.ActionArgs{Target: crate}}
	for i, p := range []simulation.Proposal{move, move, walk, walk} {
		p.Scope, p.Version, p.RequestID = scope, 1, fmt.Sprint(i)
		r, step := state.Resolve(scope, sequence, player, p, nil)
		if step == nil || r.ContinueWalk != (i == 2) {
			t.Fatalf("step %d: %+v", i, r)
		}
		cmd := townCommand{Proposal: p, continuation: i == 3}
		turn := simulation.Turn{Result: r, Scene: step.Scene}
		plain.write(&transcript, cmd, turn)
		bold.write(&styled, cmd, turn)
		story.write(&passage, cmd, turn)
		state, sequence = step.State, sequence+uint64(len(step.Events))
	}
	toward := "You walk toward the " + town.Entities[crate].Name + "."
	for _, out := range []string{transcript.String(), passage.String()} {
		if strings.Count(out, toward) != 1 || !strings.Contains(out, "introduces themselves to you. You pause your walk.") ||
			strings.Contains(out, "You reach the "+town.Entities[crate].Name+".") || state.Clock.Tick() != 4 {
			t.Fatal(out)
		}
	}
	unstyle := strings.NewReplacer("\x1b[1m", "", "\x1b[0m", "")
	if !strings.Contains(styled.String(), "\x1b[1mYou pause your walk.\x1b[0m") || unstyle.Replace(styled.String()) != transcript.String() {
		t.Fatal(styled.String())
	}
}

func TestNarrationChoiceAcrossReplay(t *testing.T) {
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	const route = "open door\ne\ne\nopen cupboard\ntake spatula\nput it in cupboard\nwait\nlook\n"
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
		if mode == "brief" && !strings.Contains(out, "Inside lies a spatula.") ||
			mode != "brief" && !strings.Contains(out, "You open the cupboard and find a spatula inside.\n\nYou pick up the spatula you saw in the cupboard.") ||
			mode == "story" && !strings.Contains(out, "You enter the bakery. The closed cupboard is beside you now.") ||
			mode == "switch" && !strings.Contains(out, "Narration is story. Choose narration brief or narration story.") {
			t.Fatal(out)
		}
		if retry := play(path, "narration\n"+route); strings.Count(retry, "already completed") != 7 ||
			!strings.Contains(retry, "Narration is brief.") || strings.Contains(retry, "Inside lies") {
			t.Fatal(retry)
		}
		head, err := storage.Replay(path, scope, 0)
		if err != nil || head.Tick != 7 || head.Sequence != 14 {
			t.Fatalf("%s: %+v, %v", mode, head, err)
		}
		var saved []*simulation.Receipt
		for i := 1; i <= 7; i++ {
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
