// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// "actions" groups what can be done by what the player wants, with things
// taking the same commands on one line; "actions all" and "actions things"
// give the commands in full. In a conversation, a follow-up shows only the
// choices under the reply, and ? shows how to answer again
// (docs/plans/terminal.md, steps 3 and 4).
func TestGroupedActionsAndShortFollowUps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "town.sqlite")
	var out, diag bytes.Buffer
	names := castNames(t, "-difficulty", "easy", "-town", "village", "-seed", "42")
	input := toTable(t, "-difficulty", "easy", "-town", "village", "-seed", "42") + // To the table, from the workplace's doorstep.
		withCastNames("actions\nactions things\nactions all\nwalk to the clerk\nwhat's up, clerk?\n?\n1\nquit\n", names)
	if code := runTown([]string{"-play", "-echo", "-difficulty", "easy", "-town", "village", "-seed", "42", "-db", path}, strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("exited %d: %s", code, diag.String())
	}
	s := out.String()
	grouped := s[strings.Index(s, "> actions\n"):strings.Index(s, "> actions things")]
	clerk, guest := tableNames(t, "-difficulty", "easy", "-town", "village", "-seed", "42")
	for _, want := range []string{"  Going: go north", "  People\n    examine, greet, talk to: " + clerk + ", " + guest, "the hamburger egg, the meatball egg", "  Your time: practise painting", "Type actions all"} {
		if !strings.Contains(grouped, want) {
			t.Fatalf("grouped list without %q:\n%s", want, grouped)
		}
	}
	if strings.Count(grouped, "\n") > 15 || strings.Contains(grouped, "walk to the hamburger egg") {
		t.Fatalf("the grouped list isn't short:\n%s", grouped)
	}
	things := s[strings.Index(s, "> actions things"):strings.Index(s, "> actions all")]
	all := s[strings.Index(s, "> actions all"):strings.Index(s, withCastNames("> walk to the clerk", names))]
	if !strings.Contains(things, "  walk to the hamburger egg") || strings.Contains(things, withCastNames("greet the clerk", names)) ||
		!strings.Contains(all, withCastNames("  greet the clerk", names)) || !strings.Contains(all, "  examine the hamburger egg") {
		t.Fatalf("a group or the full list is missing commands:\n%s\n%s", things, all)
	}
	talk := s[strings.Index(s, withCastNames("> what's up, clerk?", names)):]
	first := talk[:strings.Index(talk, "> ?")]
	asked := talk[strings.Index(talk, "> ?"):strings.Index(talk, "> 1")]
	after := talk[strings.Index(talk, "> 1"):]
	if !strings.Contains(first, "What do you say?") || !strings.Contains(first, "Enter a number") ||
		!strings.Contains(asked, "Enter a number") ||
		strings.Contains(after, "What do you say?") || strings.Contains(after, "Enter a number") || !strings.Contains(after, "  1. ") {
		t.Fatalf("the conversation's how-to isn't given once and on asking:\n%s", talk)
	}
}

// A large town's coop and street are too long to read as one list. Like things
// fold into one entry that opens; a typed command still names one egg.
func TestLongActionListsFold(t *testing.T) {
	var out, diag bytes.Buffer
	// To the coop: along to the main street, then up it (the start is the workplace's doorstep).
	input := "go to the field\n" + toThing(t, "go to the field\nquit\n", "town/laying-coop", twoOff, "-difficulty", "easy", "-town", "large", "-seed", "42") +
		"actions\nactions eggs\nactions people\nexamine the bacon egg\nquit\n"
	if code := runTown([]string{"-play", "-echo", "-difficulty", "easy", "-town", "large", "-seed", "42"}, strings.NewReader(input), &out, &diag); code != 0 {
		t.Fatalf("exited %d: %s", code, diag.String())
	}
	s := out.String()
	grouped := s[strings.Index(s, "> actions\n"):strings.Index(s, "> actions eggs")]
	if !strings.Contains(grouped, "the eggs in the laying coop…") || strings.Contains(grouped, "bacon egg") {
		t.Fatalf("eggs should be one entry:\n%s", grouped)
	}
	eggs := s[strings.Index(s, "> actions eggs"):strings.Index(s, "> actions people")]
	if !strings.Contains(eggs, "the bacon egg") || !strings.Contains(eggs, "walk to, examine") {
		t.Fatalf("opening the eggs:\n%s", eggs)
	}
	people := s[strings.Index(s, "> actions people"):strings.Index(s, "> examine")]
	if !strings.Contains(people, "  walk to, examine: ") { // Folded or not (TestFoldAfterAHandful), the people open, each with their commands.
		t.Fatalf("the people list doesn't open:\n%s", people)
	}
	examined := s[strings.Index(s, "> examine the bacon egg"):]
	if strings.Contains(examined, "can't") || strings.Contains(examined, "nobody") {
		t.Fatalf("a typed egg command should still work:\n%s", examined)
	}
}

// Six people, or six kinds of egg in one place, become one entry. Five stay listed.
func TestFoldAfterAHandful(t *testing.T) {
	names := []string{"Ada One", "Bea Two", "Cid Three", "Dee Four", "Eve Five", "Fay Six"}
	var options []simulation.ActionOption
	var targets []simulation.ObservedTarget
	for _, name := range names {
		options = append(options, simulation.ActionOption{Action: simulation.ActionApproach, Args: simulation.ActionArgs{Target: name}})
		targets = append(targets, simulation.ObservedTarget{Ref: name, Name: name})
	}
	scene := simulation.Scene{Townsfolk: names, Observation: simulation.Observation{Targets: targets}}
	groups, _ := groupActions(options, scene)
	var people actionGroup
	for _, g := range groups {
		if g.key == "people" {
			people = g
		}
	}
	if len(people.lines) != 1 || people.lines[0] != "the people here…" || len(people.opened) != 6 {
		t.Fatal(people.lines, people.opened)
	}
	tree := actionTree(options, scene)
	var found bool
	for _, c := range tree {
		if c.label == "People…" && len(c.items) == 1 && c.items[0].label == "the people here…" && len(c.items[0].items) == 6 {
			found = true
		}
	}
	if !found {
		t.Fatalf("people tree: %+v", tree)
	}
	options = options[:5]
	scene.Townsfolk = names[:5]
	scene.Targets = targets[:5]
	groups, _ = groupActions(options, scene)
	for _, g := range groups {
		if g.key == "people" && (len(g.opened) != 0 || len(g.lines) != 1 || !strings.Contains(g.lines[0], "Ada One") || !strings.Contains(g.lines[0], "Eve Five") || strings.Contains(g.lines[0], "Fay Six")) {
			t.Fatal("five stay listed", g.lines, g.opened)
		}
	}
}
