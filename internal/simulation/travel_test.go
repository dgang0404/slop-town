// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// trip asks for the same trip until it stops, as the terminal does.
func trip(t *testing.T, c *Coordinator, label string, target string) []Result {
	t.Helper()
	var results []Result
	for i := 0; i < 20; i++ {
		r := c.Submit("bakery/player", spatialProposal(c, fmt.Sprint(label, i), ActionGoInto, ActionArgs{Target: target}))
		results = append(results, r)
		if !r.ContinueWalk {
			return results
		}
	}
	t.Fatal("the trip never ended")
	return nil
}

// From the street, one trip opens the bakery door, crosses the doorway and
// goes in; another goes back out to the street. Each step is a turn.
func TestGoIntoTheBakeryInOneCommand(t *testing.T) {
	c, err := (BakerySetup{Practice: true, Difficulty: Hard}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	in := trip(t, c, "in", "bakery/bakery")
	var lines []string
	for _, r := range in {
		lines = append(lines, r.Message)
	}
	if fmt.Sprint(lines) != "[You open the door. You walk toward the bakery. You go into the bakery.]" || c.clock.Tick() != 3 {
		t.Fatal(lines, c.clock.Tick())
	}
	if !c.bakery.inPlace(c.bakery.Entities["bakery/player"].Placement.Cell, c.bakery.InteriorID) {
		t.Fatal("not inside")
	}
	again := trip(t, c, "again", "bakery/bakery")
	if len(again) != 1 || again[0].Status == "accepted" {
		t.Fatal("went into the bakery twice", again)
	}
	out := trip(t, c, "out", "bakery/street")
	if last := out[len(out)-1]; last.Message != "You step out onto the street." || len(out) != 2 {
		t.Fatal(out)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("rejected the save")
	}
	// Somewhere that isn't a place to go into is refused.
	if r := trip(t, c, "crate", "bakery/crate"); r[0].Status == "accepted" {
		t.Fatal("went into the crate", r)
	}
}

// Someone speaking to the traveller pauses the trip; otherwise it goes on
// until it arrives.
func TestATripPausesWhenSomeoneSpeaks(t *testing.T) {
	c, _ := (BakerySetup{Practice: true, Difficulty: Hard}).NewCoordinator(Scope{"bakery", "main"}, 42)
	b := c.bakery
	p := Proposal{Action: ActionGoInto, Args: ActionArgs{Target: b.InteriorID}}
	if on, paused := b.tripGoesOn(p, "bakery/player", false, nil); !on || paused {
		t.Fatal("a quiet trip stopped")
	}
	spoken := []Event{{Kind: "actors_conversed", ActorID: "bakery/porter", Payload: EventPayload{Target: "bakery/player"}}}
	if on, paused := b.tripGoesOn(p, "bakery/player", false, spoken); on || !paused {
		t.Fatal("a trip went on while someone spoke to the traveller")
	}
	if on, paused := b.tripGoesOn(p, "bakery/player", true, nil); on || !paused {
		t.Fatal("a trip went on through an introduction")
	}
}
