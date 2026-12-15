// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"reflect"
	"testing"
)

const (
	playerID = "town/player"
	doorID   = "town/door"
	crateID  = "town/object-1"
	spoonID  = "town/object-2"
)

func doorName(b *Town) string    { return b.Entities[b.streetDoorID()].Name }
func holderName(b *Town) string  { return b.Entities[b.supplyHolderID()].Name }
func utensilName(b *Town) string { return b.Entities[b.startingUtensilID()].Name }

func commitTownAction(t *testing.T, c *Coordinator, actor string, action ActionKind, args ActionArgs) (Proposal, Result) {
	t.Helper()
	tick := c.clock.Tick() + 1
	p := spatialProposal(c, fmt.Sprintf("step-%d", tick), action, args)
	r := c.Submit(actor, p)
	if r.Status != "accepted" || r.Observation.ObserverID != actor || c.clock.Tick() != tick {
		t.Fatalf("tick %d %s %+v: %+v", tick, action, args, r)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatalf("tick %d: %v", tick, err)
	}
	return p, r
}

func enterWorkplace(t *testing.T, c *Coordinator, actor string) {
	t.Helper()
	commitTownAction(t, c, actor, ActionOpen, ActionArgs{Target: doorID})
	commitTownAction(t, c, actor, ActionMove, ActionArgs{Direction: East})
	commitTownAction(t, c, actor, ActionMove, ActionArgs{Direction: East})
}

func checkSpoon(t *testing.T, c *Coordinator, parent Placement, cell CellPosition) {
	t.Helper()
	pos, err := c.town.PositionOf(spoonID)
	if err != nil || pos != cell || c.town.Entities[spoonID].Placement != parent {
		t.Fatalf("spoon placement %+v at %+v, want %+v at %+v (error %v)", c.town.Entities[spoonID].Placement, pos, parent, cell, err)
	}
}

func rejectTownAction(t *testing.T, c *Coordinator, actor string, action ActionKind, args ActionArgs, code string) Result {
	t.Helper()
	r := submitUnchanged(t, c, actor, spatialProposal(c, "rejected", action, args))
	if r.Status != "rejected" || r.Code != code {
		t.Fatalf("%s %+v: got %+v, want %s", action, args, r, code)
	}
	return r
}

func TestTownInventoryWalkthrough(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		seed int64
		row  int
	}{{42, 1}, {43, 2}} {
		t.Run(fmt.Sprint(tc.seed), func(t *testing.T) {
			c := townCoordinator(t, tc.seed)
			street := CellPosition{c.town.FloorID, 1, tc.row}
			interior := CellPosition{c.town.FloorID, 3, tc.row}
			enterWorkplace(t, c, playerID)
			commitTownAction(t, c, playerID, ActionOpen, ActionArgs{Target: crateID})
			take, receipt := commitTownAction(t, c, playerID, ActionTake, ActionArgs{Target: spoonID})
			checkSpoon(t, c, Placement{HolderID: playerID}, interior)
			commitTownAction(t, c, playerID, ActionClose, ActionArgs{Target: crateID})
			commitTownAction(t, c, playerID, ActionMove, ActionArgs{Direction: West})
			commitTownAction(t, c, playerID, ActionMove, ActionArgs{Direction: West})
			commitTownAction(t, c, playerID, ActionClose, ActionArgs{Target: doorID})
			checkSpoon(t, c, Placement{HolderID: playerID}, street)
			commitTownAction(t, c, playerID, ActionDrop, ActionArgs{Target: spoonID})
			checkSpoon(t, c, Placement{Cell: street}, street)
			if c.clock.Tick() != 10 || c.town.Entities[doorID].Open || c.town.Entities[crateID].Open ||
				len(c.town.Entities) != 4 || !maps.Equal(c.clock.draws, map[string]uint64{"geography": 1}) {
				t.Fatal("unexpected final bakery state")
			}
			history := c.History()
			if len(history) != 20 {
				t.Fatalf("got %d events, want 20", len(history))
			}
			for _, want := range []struct {
				tick int
				kind string
				data EventPayload
			}{
				{4, "container_opened", EventPayload{Target: crateID}},
				{5, "item_taken", EventPayload{Target: spoonID, HolderID: playerID}},
				{6, "container_closed", EventPayload{Target: crateID}},
				{10, "item_dropped", EventPayload{Target: spoonID, Destination: street}},
			} {
				parent, e := history[2*want.tick-2], history[2*want.tick-1]
				if e.Tick != int64(want.tick) || e.Kind != want.kind || e.Payload != want.data ||
					parent.Kind != "tick_advanced" || e.ParentID != parent.ID || e.ActorID != playerID {
					t.Fatalf("tick %d: unexpected event %+v", want.tick, e)
				}
			}
			if got := submitUnchanged(t, c, playerID, take); !reflect.DeepEqual(got, receipt) {
				t.Fatalf("late take retry returned %+v, want %+v", got, receipt)
			}
		})
	}
}

func TestTownInventoryPutBack(t *testing.T) {
	t.Parallel()
	c := fullTownCoordinator(t, 42)
	enterWorkplace(t, c, playerID)
	spoon, crate := ActionArgs{Target: spoonID}, ActionArgs{Target: crateID}
	put := ActionArgs{Target: spoonID, Container: crateID}
	rejectTownAction(t, c, playerID, ActionTake, crate, "not_portable")
	hidden := rejectTownAction(t, c, playerID, ActionTake, spoon, "target_unavailable")
	missing := rejectTownAction(t, c, playerID, ActionTake, ActionArgs{Target: "town/absent"}, "target_unavailable")
	if !reflect.DeepEqual(hidden, missing) {
		t.Fatal("closed crate disclosed its contents")
	}
	commitTownAction(t, c, playerID, ActionOpen, crate)
	rejectTownAction(t, c, playerID, ActionPut, put, "target_unavailable")
	rejectTownAction(t, c, playerID, ActionDrop, spoon, "target_unavailable")
	commitTownAction(t, c, playerID, ActionTake, spoon)
	commitTownAction(t, c, playerID, ActionClose, crate)
	rejectTownAction(t, c, playerID, ActionPut, put, "target_unavailable")
	commitTownAction(t, c, playerID, ActionOpen, crate)
	commitTownAction(t, c, playerID, ActionMove, ActionArgs{Direction: East})
	rejectTownAction(t, c, playerID, ActionPut, put, "target_unavailable")
	commitTownAction(t, c, playerID, ActionMove, ActionArgs{Direction: West})
	p, receipt := commitTownAction(t, c, playerID, ActionPut, put)
	checkSpoon(t, c, Placement{HolderID: crateID}, c.town.Entities[crateID].Placement.Cell)
	history := c.History()
	if e := history[len(history)-1]; e.Kind != "item_put" || e.Payload != (EventPayload{Target: spoonID, HolderID: crateID}) {
		t.Fatalf("unexpected put event: %+v", e)
	}
	commitTownAction(t, c, playerID, ActionClose, crate)
	if got := submitUnchanged(t, c, playerID, p); !reflect.DeepEqual(got, receipt) {
		t.Fatalf("late put retry: %+v", got)
	}
	p.Args.Container = doorID
	if got := submitUnchanged(t, c, playerID, p); got.Code != "request_conflict" {
		t.Fatalf("changed destination on retry: %+v", got)
	}
}

func TestTownInventoryReachAndOwnership(t *testing.T) {
	t.Parallel()
	c := townCoordinator(t, 42)
	const baker = "town/baker"
	c.town.Entities[baker] = c.town.Entities[playerID]
	enterWorkplace(t, c, baker)
	spoon := ActionArgs{Target: spoonID}
	commitTownAction(t, c, baker, ActionOpen, ActionArgs{Target: crateID})
	rejectTownAction(t, c, playerID, ActionTake, spoon, "target_unavailable")
	commitTownAction(t, c, baker, ActionTake, spoon)
	commitTownAction(t, c, baker, ActionDrop, spoon)
	rejectTownAction(t, c, playerID, ActionTake, spoon, "target_unavailable")
	commitTownAction(t, c, playerID, ActionMove, ActionArgs{Direction: East})
	commitTownAction(t, c, playerID, ActionTake, spoon)
	rejectTownAction(t, c, baker, ActionTake, spoon, "target_unavailable")
	rejectTownAction(t, c, baker, ActionPut, ActionArgs{Target: spoonID, Container: crateID}, "target_unavailable")
	rejectTownAction(t, c, baker, ActionDrop, spoon, "target_unavailable")
	rejectTownAction(t, c, playerID, ActionPut, spoon, "invalid_request")
	rejectTownAction(t, c, playerID, ActionDrop, ActionArgs{Target: spoonID, Container: crateID}, "invalid_request")
}
