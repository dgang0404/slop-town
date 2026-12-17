// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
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
