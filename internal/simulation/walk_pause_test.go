// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A walk to a place stops when someone shouts for help within earshot, as it
// does when someone speaks to the walker, and goes on for a shout too far off
// to hear (owner, 23 December 2026).
func TestAWalkStopsForAShoutForHelp(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	me, other := b.playerID(), b.TownsfolkID(1)
	street, _, ok := b.placeFront(b.Businesses[0].FloorID)
	if !ok || !b.isFloorCell(street) {
		t.Fatal("no street in front of the first shop", street)
	}
	moveTo(b, me, Placement{Cell: street})
	p := Proposal{Action: ActionGoInto, Args: ActionArgs{Target: "town/workplace"}}
	near := Event{Kind: "alarm_raised", ActorID: other, Payload: EventPayload{Destination: street}}
	if on, paused := b.tripGoesOn(p, me, false, []Event{near}); on || !paused {
		t.Fatal("a shout for help close by doesn't stop the walk")
	}
	if on, paused := b.tripGoesOn(p, me, false, nil); !on || paused {
		t.Fatal("a quiet street stops the walk")
	}
	mine := Event{Kind: "alarm_raised", ActorID: me, Payload: EventPayload{Destination: street}}
	if on, _ := b.tripGoesOn(p, me, false, []Event{mine}); !on {
		t.Fatal("the walker's own shout stops their walk")
	}
}
