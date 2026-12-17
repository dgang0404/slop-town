// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// trip asks for the same trip until it stops, as the terminal does.
func trip(t *testing.T, c *Coordinator, label string, target string) []Result {
	t.Helper()
	var results []Result
	for i := 0; i < 20; i++ {
		r := c.Submit("town/player", spatialProposal(c, fmt.Sprint(label, i), ActionGoInto, ActionArgs{Target: target}))
		results = append(results, r)
		if !r.ContinueWalk {
			return results
		}
	}
	t.Fatal("the trip never ended")
	return nil
}

// From the street, one trip walks to the bakery's door and goes in, as into
// any shop; another goes back out to the street. Each step is a turn.
func TestGoIntoTheTownInOneCommand(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	in := trip(t, c, "in", "town/bakery")
	var lines []string
	for _, r := range in {
		lines = append(lines, strings.SplitN(r.Message, "\n", 2)[0]) // A worker at the shopfront may greet them too.
	}
	walk := strings.Repeat("You walk toward the bakery. ", len(lines)-1)
	if fmt.Sprint(lines) != "["+walk+"You go into the bakery.]" || c.clock.Tick() != int64(len(lines)) {
		t.Fatal(lines, c.clock.Tick())
	}
	if !c.town.inPlace(c.town.Entities["town/player"].Placement.Cell, c.town.InteriorID) {
		t.Fatal("not inside")
	}
	again := trip(t, c, "again", "town/bakery")
	if len(again) != 1 || again[0].Status == "accepted" {
		t.Fatal("went into the bakery twice", again)
	}
	out := trip(t, c, "out", "town/street")
	// Going out the door, as from any shop (workplace_floor.go).
	if last := out[len(out)-1]; !strings.HasPrefix(last.Message, "You go out onto the street.") || len(out) != 1 {
		t.Fatalf("%d %q", len(out), last.Message)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}
	// Somewhere that isn't a place to go into is refused.
	if r := trip(t, c, "crate", c.town.supplyHolderID()); r[0].Status == "accepted" {
		t.Fatal("went into the crate", r)
	}
}

// Someone speaking to the traveller pauses the trip; otherwise it goes on
// until it arrives.
func TestATripPausesWhenSomeoneSpeaks(t *testing.T) {
	t.Parallel()
	c, _ := fullTown(TownSetup{Difficulty: Hard}).NewCoordinator(Scope{"town", "main"}, 42)
	b := c.town
	p := Proposal{Action: ActionGoInto, Args: ActionArgs{Target: b.InteriorID}}
	if on, paused := b.tripGoesOn(p, "town/player", false, nil); !on || paused {
		t.Fatal("a quiet trip stopped")
	}
	spoken := []Event{{Kind: "actors_conversed", ActorID: b.TownsfolkID(1), Payload: EventPayload{Target: "town/player"}}}
	if on, paused := b.tripGoesOn(p, "town/player", false, spoken); on || !paused {
		t.Fatal("a trip went on while someone spoke to the traveller")
	}
	if on, paused := b.tripGoesOn(p, "town/player", true, nil); on || !paused {
		t.Fatal("a trip went on through an introduction")
	}
}
