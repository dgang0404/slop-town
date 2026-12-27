// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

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
	scene.Details = map[string]simulation.VisibleDetail{}
	for i, name := range names {
		scene.Details[name] = simulation.VisibleDetail{Cell: simulation.CellPosition{X: 5 + i}}
	}
	// The menu keeps what's out of reach in one entry, so it doesn't bury who is near.
	if tree := actMenu(scene, nil, options, ""); len(tree) != 1 || !strings.HasPrefix(tree[0].label, "People further off…") || len(tree[0].items) != 6 {
		t.Fatalf("people further off: %+v", tree)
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

// A large town's coop and street are too long to read as one list. Like things
// fold into one entry that opens; a typed command still names one egg.
func TestLongActionListsFold(t *testing.T) {
	var out, diag bytes.Buffer
	// To the coop: along to the main street, then up it (the start is the workplace's doorstep).
	input := "go to the field\n" + toThing(t, "go to the field\nquit\n", "town/laying-coop", twoOff, "-difficulty", "easy", "-town", "large", "-seed", "42") +
		"wait until noon\nactions\nactions eggs\nactions people\nexamine the bacon egg\nquit\n"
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
	if !strings.Contains(people, "\nPeople\n") || !strings.Contains(people, "examine") { // Folded or not (TestFoldAfterAHandful), the people open, each with their commands.
		t.Fatalf("the people list doesn't open:\n%s", people)
	}
	examined := s[strings.Index(s, "> examine the bacon egg"):]
	if strings.Contains(examined, "can't") || strings.Contains(examined, "nobody") {
		t.Fatalf("a typed egg command should still work:\n%s", examined)
	}
}
