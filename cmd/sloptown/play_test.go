// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestParseTownAction(t *testing.T) {
	for _, tc := range []struct {
		line string
		want simulation.ActionKind
		args simulation.ActionArgs
	}{
		{"wait", simulation.ActionWait, simulation.ActionArgs{}},
		{"rest", simulation.ActionRest, simulation.ActionArgs{}},
		{"open the workplace door", simulation.ActionOpen, simulation.ActionArgs{Target: "workplace door"}},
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
		{"enter the workplace", simulation.ActionEnter, simulation.ActionArgs{}},
		{"enter", simulation.ActionEnter, simulation.ActionArgs{}},
		{"go in", simulation.ActionEnter, simulation.ActionArgs{}},
		{"go inside", simulation.ActionEnter, simulation.ActionArgs{}},
		{"walk into the workplace", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/workplace"}},
		{"go into the workplace", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/workplace"}},
		{"go into the shop", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/workplace"}},
		{"go out to the street", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/street"}},
		{"go home", simulation.ActionGoHome, simulation.ActionArgs{}},
		{"go to work", simulation.ActionGoInto, simulation.ActionArgs{Target: "town/work"}},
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
	for line, want := range map[string]string{"play chess": "chess", "play a game of darts": "darts", "play poker": "poker"} {
		action, args, err := parseTownAction(strings.Fields(line))
		same, sameArgs, sameErr := parseTownAction(strings.Fields(want))
		if err != nil || sameErr != nil || action != same || args != sameArgs {
			t.Errorf("%q produced %q %+v, %v", line, action, args, err)
		}
	}
	if action, args, err := parseTownAction(strings.Fields("enter the crate")); err != nil || action != simulation.ActionGoInto || args.Target != "town/crate" {
		t.Errorf("enter the crate produced %q %+v, %v", action, args, err)
	}
	for _, line := range []string{"rest baker", "wait twice", "open the", "pick", "pick up", "discreetly", "quietly take the", "quietly open crate", "go northeast", "east twice", "put spoon", "put the in crate", "put spoon in", "dance"} {
		if _, _, err := parseTownAction(strings.Fields(line)); err == nil {
			t.Errorf("accepted malformed command %q", line)
		}
	}
}
