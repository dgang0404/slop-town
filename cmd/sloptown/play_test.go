// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage"
)

func TestParseTownAction(t *testing.T) {
	for _, tc := range []struct {
		line string
		want simulation.ActionKind
		args simulation.ActionArgs
	}{
		{"wait", simulation.ActionWait, simulation.ActionArgs{}},
		{"rest", simulation.ActionRest, simulation.ActionArgs{}},
		{"open the bakery door", simulation.ActionOpen, simulation.ActionArgs{Target: "bakery door"}},
		{"close a crate", simulation.ActionClose, simulation.ActionArgs{Target: "crate"}},
		{"n", simulation.ActionMove, simulation.ActionArgs{Direction: simulation.North}},
		{"go south", simulation.ActionMove, simulation.ActionArgs{Direction: simulation.South}},
		{"move e", simulation.ActionMove, simulation.ActionArgs{Direction: simulation.East}},
		{"walk west", simulation.ActionMove, simulation.ActionArgs{Direction: simulation.West}},
		{"pick up the wooden spoon", simulation.ActionTake, simulation.ActionArgs{Target: "wooden spoon"}},
		{"get wooden spoon", simulation.ActionTake, simulation.ActionArgs{Target: "wooden spoon"}},
		{"discreetly take the wooden spoon", simulation.ActionDiscreetTake, simulation.ActionArgs{Target: "wooden spoon"}},
		{"quietly take it", simulation.ActionDiscreetTake, simulation.ActionArgs{Target: "it"}},
		{"put a wooden spoon into the crate", simulation.ActionPut, simulation.ActionArgs{Target: "wooden spoon", Container: "crate"}},
		{"drop the wooden spoon", simulation.ActionDrop, simulation.ActionArgs{Target: "wooden spoon"}},
		{"enter the bakery", simulation.ActionEnter, simulation.ActionArgs{}},
		{"enter", simulation.ActionEnter, simulation.ActionArgs{}},
		{"go in", simulation.ActionEnter, simulation.ActionArgs{}},
		{"go inside", simulation.ActionEnter, simulation.ActionArgs{}},
		{"walk into the bakery", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/bakery"}},
		{"go into the bakery", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/bakery"}},
		{"go into the shop", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/bakery"}},
		{"go out to the street", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/street"}},
		{"go into the workroom", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/workroom"}},
		{"go home", simulation.ActionGoHome, simulation.ActionArgs{}},
		{"go into my apartment", simulation.ActionGoHome, simulation.ActionArgs{}},
	} {
		action, args, err := parseTownAction(strings.Fields(tc.line))
		if err != nil || action != tc.want || args != tc.args {
			t.Errorf("%q produced %q %+v, %v", tc.line, action, args, err)
		}
	}
	// A place the parser doesn't know may be a business on the street, so the
	// game decides (step 5 of docs/plans/procedural-towns.md).
	if action, args, err := parseTownAction(strings.Fields("go into the crate")); err != nil || action != simulation.ActionGoInto || args.Target != "town/crate" {
		t.Errorf("go into the crate produced %q %+v, %v", action, args, err)
	}
	for _, line := range []string{"rest baker", "wait twice", "open the", "pick", "pick up", "discreetly", "quietly take the", "quietly open crate", "go northeast", "east twice", "put spoon", "put the in crate", "put spoon in", "enter the crate", "dance"} {
		if _, _, err := parseTownAction(strings.Fields(line)); err == nil {
			t.Errorf("accepted malformed command %q", line)
		}
	}
}

func TestTownPlaySession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "town.sqlite")
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	play := func(batch, input string) string {
		t.Helper()
		var out, diag bytes.Buffer
		code := runTown([]string{"-play", "-minute-clock=false", "-seed", "42", "-db", path, "-batch", batch}, strings.NewReader(input), &out, &diag)
		if code != 0 || diag.Len() != 0 {
			t.Fatalf("session exited %d: %s", code, diag.String())
		}
		return out.String()
	}
	// A fresh session can recover from syntax errors and rejected proposals.
	street := play("errors", "help\nlook\nWhat can I do here?\nactions all\nflap\neast\nopen the cupboard\nopen the spatula\nquit\n")
	if !strings.Contains(street, "I don't understand") || !strings.Contains(street, "You can't move there") ||
		strings.Count(street, "You can't reach that target.") != 2 || strings.Contains(street, "crate") || strings.Contains(street, "spoon") {
		t.Fatalf("unexpected response from the street: %s", street)
	}
	cp, err := storage.SaveCheckpoint(path, scope)
	if err != nil || cp.Tick != 0 || cp.Sequence != 0 {
		t.Fatalf("queries or rejected input advanced the save: %+v, %v", cp, err)
	}
	play("pickup", "east\n OPEN   the painted door.\r\nGO East\ne\nopen the cupboard\nactions all\npick up the spatula\n")
	// Canonically equivalent phrases use the existing receipts across sessions.
	retry := play("pickup", "east\nopen painted door\nwalk east\nmove east\nopen cupboard\nget spatula\n")
	if strings.Count(retry, "already completed") != 5 {
		t.Fatalf("retry did not reuse all five receipts: %s", retry)
	}
	out := play("return", "close the cupboard\nwest\nw\nclose door\ndrop spatula\nlook\n")
	if !strings.Contains(out, "You see the spatula here.") {
		t.Fatalf("unexpected final scene: %s", out)
	}
	head, err := storage.Replay(path, scope, cp.Sequence)
	const want = "5f9fcfc140e598b7d573a17eab3c3986f784680a53d75613e41435533dd19c19"
	if err != nil || head.Hash != want || head.Tick != 10 || head.Sequence != 20 {
		t.Fatalf("parsed walkthrough diverged from Phase 2: %+v, %v", head, err)
	}
}

func TestBakerTerminalSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "town.sqlite")
	run := func(input string, args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if code := runTown(append([]string{"-db", path}, args...), strings.NewReader(input), &out, &diag); code != 0 {
			t.Fatalf("bakery %v exited %d: %s", args, code, diag.String())
		}
		return out.String()
	}
	start := run("look\nactions all\neast\n", "-resident", "-play")
	var profile, diag bytes.Buffer
	if code := runActorInspection("profile", []string{"-db", path, "-actor", "town/baker"}, &profile, &diag); code != 0 || !strings.Contains(profile.String(), "40% chance of resting in place") {
		t.Fatalf("inspect profile: exit %d, %s, %s", code, profile.String(), diag.String())
	}
	s := simulation.Scope{WorldID: "town", TimelineID: "main"}
	cp, err := storage.SaveCheckpoint(path, s)
	if err != nil || cp.Tick != 0 || strings.Contains(start, "the baker ") || !strings.Contains(start, "  wait\n") {
		t.Fatalf("starting street: %s, checkpoint %+v, %v", start, cp, err)
	}
	first := run("", "-full", "-batch", "visit", "wait")
	if !strings.Contains(first, "You see the open painted door") || !strings.Contains(first, "You see the baker to the east.") {
		t.Fatal(first)
	}
	visit := run("wait\nwait\nwait\nlook\n", "-play", "-batch", "visit")
	if strings.Count(visit, "already completed") != 1 || strings.Contains(visit, "You wait.") ||
		!strings.Contains(visit, "The baker draws closer.") || !strings.Contains(visit, "You see the baker here.") {
		t.Fatal(visit)
	}
	head, err := storage.Replay(path, s, 0)
	if err != nil || head.Tick != 3 || head.Sequence != 11 {
		t.Fatalf("resumed visit: %+v, %v", head, err)
	}
	if !strings.Contains(start, "  rest\n") || !strings.Contains(run("", "-batch", "break", "rest"), "You sit down.") {
		t.Fatal("the terminal should offer rest and commit the player's break")
	}
	if out := run("rest\nlook\n", "-batch", "break", "-play"); !strings.Contains(out, "already completed") || !strings.Contains(out, "You are sitting down.") {
		t.Fatal(out)
	}
	run("", "-timeline", "classic")
	classic := run("", "-timeline", "classic", "-resident", "wait")
	if strings.Contains(classic, "the baker ") || strings.Contains(classic, "the open painted door") {
		t.Fatal("reopening a classic timeline changed its content:", classic)
	}
}

func TestTownActionDiscovery(t *testing.T) {
	const allMoves = "go north|go east|go south|go west"
	steps := []struct {
		input string
		menu  string
	}{
		{"", "go north|go south|go west|go into the bakery|open the painted door"},
		{"open the painted door", allMoves + "|enter the bakery|go into the bakery|close the painted door"},
		{"go east", "go east|go west|enter the bakery|go into the bakery|go out to the street|walk to the cupboard"}, // The doorway is occupied. The visible cupboard is out of reach.
		{"go east", allMoves + "|go out to the street|close the painted door|open the cupboard"},
		{"open the cupboard", allMoves + "|go out to the street|close the painted door|close the cupboard|take the spatula"},
		{"take the spatula", allMoves + "|go out to the street|close the painted door|close the cupboard|drop the spatula|put the spatula in the cupboard"},
		{"put the spatula in the cupboard", allMoves + "|go out to the street|close the painted door|close the cupboard|take the spatula"},
		{"go west\ngo west", allMoves + "|enter the bakery|go into the bakery|close the painted door"},
	}
	for _, mode := range []string{"memory", "sqlite"} {
		t.Run(mode, func(t *testing.T) {
			args := []string{"-play", "-seed", "42"}
			path := filepath.Join(t.TempDir(), "bakery.sqlite")
			if mode == "sqlite" {
				args = append(args, "-db", path)
			}
			var input strings.Builder
			for _, s := range steps {
				input.WriteString(s.input + "\nACTIONS  all\n")
			}
			run := func(lines string) string {
				t.Helper()
				var out, diag bytes.Buffer
				if code := runTown(args, strings.NewReader(lines), &out, &diag); code != 0 {
					t.Fatalf("session exited %d: %s", code, diag.String())
				}
				return out.String()
			}
			menus := strings.Split(run(input.String()), "Available actions\n")[1:]
			if len(menus) != len(steps) {
				t.Fatalf("got %d menus, want %d", len(menus), len(steps))
			}
			for i, menu := range menus {
				got, _, _ := strings.Cut(strings.TrimSuffix(menu, "\n"), "\n\n")
				want := "  " + strings.ReplaceAll(steps[i].menu+"|wait", "|", "\n  ")
				if got != want {
					t.Errorf("step %d after %q:\ngot\n%s\nwant\n%s", i, steps[i].input, got, want)
				}
			}
			if mode == "sqlite" {
				reopened := run("actions all\n")
				if !strings.HasSuffix(reopened, "Available actions\n"+menus[len(menus)-1]) {
					t.Fatalf("reopened street offered different actions: %s", reopened)
				}
			}
		})
	}
}
