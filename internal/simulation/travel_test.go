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
		r := c.Submit("town/player", spatialProposal(c, fmt.Sprint(label, i), ActionGoInto, ActionArgs{Target: target}))
		results = append(results, r)
		if !r.ContinueWalk {
			return results
		}
	}
	t.Fatal("the trip never ended")
	return nil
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
