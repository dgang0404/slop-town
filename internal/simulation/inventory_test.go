// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"reflect"
	"strings"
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

// fullEnterWorkplace walks the actor to the workplace's door, in, and
// beside the crate on its own floor (workplace_floor.go), waiting a turn
// when someone stands in the way.
func fullEnterWorkplace(t *testing.T, c *Coordinator, actor string) {
	t.Helper()
	fullWalkTo(t, c, actor, c.town.workplaceDoorstep())
	commitTownAction(t, c, actor, ActionGoInto, ActionArgs{Target: c.town.InteriorID})
	fullWalkTo(t, c, actor, c.town.dutySpot("supplies"))
}

// fullLeaveWorkplace walks back to the door and out onto the street.
func fullLeaveWorkplace(t *testing.T, c *Coordinator, actor string) {
	t.Helper()
	fullWalkTo(t, c, actor, c.town.frontCell())
	commitTownAction(t, c, actor, ActionGoInto, ActionArgs{Target: c.town.StreetID})
}

// fullWalkTo walks the actor to a square on their floor, a turn at a time.
func fullWalkTo(t *testing.T, c *Coordinator, actor string, goal CellPosition) {
	t.Helper()
	for range 60 {
		at := c.town.Entities[actor].Placement.Cell
		if at == goal {
			return
		}
		_, dir, ok := c.town.routeStep(at, func(x CellPosition) bool { return x == goal })
		if !ok {
			t.Fatal("no way to", goal, "from", at)
		}
		p := spatialProposal(c, fmt.Sprint("walk-", c.clock.Tick()+1), ActionMove, ActionArgs{Direction: dir})
		if r := c.Submit(actor, p); r.Status != "accepted" {
			if r.Code != "movement_blocked" {
				t.Fatal(r)
			}
			commitTownAction(t, c, actor, ActionWait, ActionArgs{})
		}
	}
	t.Fatalf("%s never got to %v", actor, goal)
}

// sameView is an action's own view against a fresh look a moment later:
// the same, except that something first seen in the action is "a" thing
// there and "the" thing after (first sightings, observation.go), and a sound
// heard during the action has passed.
func sameView(action, fresh Observation) bool {
	action.Heard, fresh.Heard = nil, nil
	action.Text = strings.ReplaceAll(action.Text, "You see a ", "You see the ")
	action.Text = strings.ReplaceAll(action.Text, "You see an ", "You see the ")
	fresh.Text = strings.ReplaceAll(fresh.Text, "You see an ", "You see the ")
	return reflect.DeepEqual(action, fresh)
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

// The player walks in, takes the workplace's utensil from its holder, walks
// out and drops it on the street. The town acts too, so the player's own
// events are picked out.
func TestTownInventoryWalkthrough(t *testing.T) {
	retiredWithTheCorner(t)
	t.Parallel()
	for _, seed := range []int64{42, 43} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			c := fullTownCoordinator(t, seed)
			door := c.town.Entities[doorID].Placement.Cell
			street, interior := door, door
			street.X--
			interior.X++
			fullEnterWorkplace(t, c, playerID)
			_, opened := commitTownAction(t, c, playerID, ActionOpen, ActionArgs{Target: crateID})
			take, receipt := commitTownAction(t, c, playerID, ActionTake, ActionArgs{Target: spoonID})
			checkSpoon(t, c, Placement{HolderID: playerID}, interior)
			commitTownAction(t, c, playerID, ActionClose, ActionArgs{Target: crateID})
			fullLeaveWorkplace(t, c, playerID)
			checkSpoon(t, c, Placement{HolderID: playerID}, street)
			_, dropped := commitTownAction(t, c, playerID, ActionDrop, ActionArgs{Target: spoonID})
			checkSpoon(t, c, Placement{Cell: street}, street)
			if c.town.Entities[crateID].Open {
				t.Fatal("the holder was left open")
			}
			var mine []Event
			for _, e := range c.History() {
				if e.ActorID == playerID && strings.HasPrefix(e.Kind, "container_") || e.ActorID == playerID && strings.HasPrefix(e.Kind, "item_") {
					mine = append(mine, e)
				}
			}
			want := []struct {
				kind string
				data EventPayload
			}{
				{"container_opened", EventPayload{Target: crateID}},
				{"item_taken", EventPayload{Target: spoonID, HolderID: playerID}},
				{"container_closed", EventPayload{Target: crateID}},
				{"item_dropped", EventPayload{Target: spoonID, Destination: street}},
			}
			if len(mine) != len(want) {
				kinds := []string{}
				for _, e := range mine {
					kinds = append(kinds, e.Kind)
				}
				t.Fatalf("got the player's events %v", kinds)
			}
			for i, w := range want {
				if e := mine[i]; e.Kind != w.kind || e.Payload.Target != w.data.Target || e.Payload.HolderID != w.data.HolderID || e.Payload.Destination != w.data.Destination {
					t.Fatalf("event %d: %s %#v, want %s %#v", i, e.Kind, e.Payload, w.kind, w.data)
				}
			}
			if mine[0].Tick >= mine[1].Tick || opened.Status != "accepted" || dropped.Status != "accepted" {
				t.Fatal("out of order")
			}
			if got := submitUnchanged(t, c, playerID, take); !reflect.DeepEqual(got, receipt) {
				t.Fatalf("late take retry returned %+v, want %+v", got, receipt)
			}
		})
	}
}

func TestTownInventoryPutBack(t *testing.T) {
	retiredWithTheCorner(t)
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
	retiredWithTheCorner(t)
	t.Parallel()
	c := fullTownCoordinator(t, 42)
	baker := workerID(t, c.town, 0)
	putAt(c, baker, c.town.Entities[playerID].Placement, false)
	fullEnterWorkplace(t, c, baker)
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
