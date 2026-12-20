package main

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The toilet and sleep are in the menu wherever the player is, saying where to
// go when they can't be done here, and choosing one that can't says so too.
func TestLookingAfterYourselfIsAlwaysThere(t *testing.T) {
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	c, err := measureSetup(7).NewCoordinator(scope, 7)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for turn, action := range []simulation.ActionKind{simulation.ActionWait, simulation.ActionGoOut, simulation.ActionWait} {
		c.Submit(player, simulation.Proposal{Scope: scope, Version: 1, RequestID: string(rune('a' + turn)), Action: action})
		scene, err := c.Scene(player)
		if err != nil {
			t.Fatal(err)
		}
		options, err := c.AvailableActions(player)
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range options {
			seen[string(o.Action)] = true
		}
		have := map[string]string{}
		for _, item := range selfMenu(scene, c.Town(), options).items {
			have[item.value] = item.label
		}
		for _, want := range []string{"go to the toilet", "sleep", "how to play looking after yourself"} {
			if have[want] == "" {
				t.Fatalf("turn %d: no %q in %v", turn, want, have)
			}
		}
		if offers(options, simulation.ActionToilet) && !strings.Contains(have["go to the toilet"], "there's one here") {
			t.Fatal("it can be done, and the menu doesn't say so:", have["go to the toilet"])
		}
		if !offers(options, simulation.ActionSleep) && !strings.Contains(have["sleep"], "go home first") {
			t.Fatal(have["sleep"])
		}
	}
	if a, _, err := parseTownAction([]string{"go", "to", "the", "toilet"}); err != nil || a != simulation.ActionToilet {
		t.Fatal(a, err)
	}
}
