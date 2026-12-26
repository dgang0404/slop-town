package main

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Looking after yourself offers only what can be done here (owner, 24
// December 2026). Away from their own bed, Go home is there and says why.
func TestLookingAfterYourselfOffersWhatCanBeDone(t *testing.T) {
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
		_, need, here := c.Town().ToiletNow(scene)
		if (have["go to the toilet"] != "") != (need && here) {
			t.Fatalf("turn %d: needed %v, here %v: %v", turn, need, here, have)
		}
		if (have["sleep"] != "") != offers(options, simulation.ActionSleep) {
			t.Fatalf("turn %d: sleep: %v", turn, have)
		}
		if (have["go home"] != "") != (!offers(options, simulation.ActionSleep) && offers(options, simulation.ActionGoHome)) {
			t.Fatalf("turn %d: go home: %v", turn, have)
		}
		stand, bath, _ := c.Town().WashingNow(scene)
		if (have["wash"] != "") != (stand != "") || (have["have a bath"] != "") != (bath != "") {
			t.Fatalf("turn %d: washing at %q, %q: %v", turn, stand, bath, have)
		}
	}
	if !seen[string(simulation.ActionSleep)] || !seen[string(simulation.ActionGoHome)] {
		t.Fatal("never both at home and out:", seen)
	}
	if a, _, err := parseTownAction([]string{"go", "to", "the", "toilet"}); err != nil || a != simulation.ActionToilet {
		t.Fatal(a, err)
	}
}
