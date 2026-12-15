// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"
)

func townCoordinator(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	c, err := (TownSetup{}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// fullTownCoordinator is townCoordinator on a full town (full-town-cleanup.md); townCoordinator keeps the
// practice town for the tests not moved yet.
func fullTownCoordinator(t *testing.T, seed int64) *Coordinator {
	t.Helper()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, seed)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func spatialProposal(c *Coordinator, id string, action ActionKind, args ActionArgs) Proposal {
	return Proposal{Scope: c.scope, Version: 1, RequestID: id, Action: action, Args: args}
}

// Retries and rejections must preserve the entire committed state.
func submitUnchanged(t *testing.T, c *Coordinator, actor string, p Proposal) Result {
	t.Helper()
	clock, history, receipts := snapshot(t, c.clock), c.History(), maps.Clone(c.receipts)
	state := *c.town
	state.Entities = maps.Clone(c.town.Entities)
	r := c.Submit(actor, p)
	if !bytes.Equal(clock, snapshot(t, c.clock)) || !slices.Equal(history, c.History()) ||
		!reflect.DeepEqual(&state, c.town) || !maps.Equal(receipts, c.receipts) {
		t.Fatalf("%s changed committed state: %+v", p.RequestID, r)
	}
	return r
}

func TestTownDoorWalk(t *testing.T) {
	t.Parallel()
	for _, seed := range []int64{42, 43} {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			c := fullTownCoordinator(t, seed)
			const actor = "town/player"
			door := ActionArgs{Target: "town/door"}
			// The player starts on the street just outside the door.
			at := c.town.Entities[door.Target].Placement.Cell
			moveTo(c.town, actor, Placement{Cell: CellPosition{at.FloorID, at.X - 1, at.Y}})
			east, west := ActionArgs{Direction: East}, ActionArgs{Direction: West}
			open := spatialProposal(c, "open", ActionOpen, door)
			enter := spatialProposal(c, "enter", ActionMove, east)
			closeDoor := spatialProposal(c, "close", ActionClose, door)
			if r := submitUnchanged(t, c, actor, enter); r.Code != "movement_blocked" {
				t.Fatalf("walked through a closed door: %+v", r)
			}
			steps := []struct {
				proposal Proposal
				kind     string
				x        int // From the door: -1 outside, 0 in the doorway, 1 inside.
				open     bool
			}{
				{open, "door_opened", -1, true},
				{enter, "actor_moved", 0, true},
				{spatialProposal(c, "inside", ActionMove, east), "actor_moved", 1, true},
				{spatialProposal(c, "leave", ActionMove, west), "actor_moved", 0, true},
				{spatialProposal(c, "outside", ActionMove, west), "actor_moved", -1, true},
				{closeDoor, "door_closed", -1, false},
			}
			var openResult Result
			for i, s := range steps {
				start := c.clock.Tick()
				r := c.Submit(actor, s.proposal)
				pos := CellPosition{at.FloorID, at.X + s.x, at.Y}
				if r.Status != "accepted" || r.Observation.ObserverID != actor || r.Observation.Text == "" ||
					c.clock.Tick() != start+1 || c.town.Entities[actor].Placement.Cell != pos ||
					c.town.Entities[door.Target].Open != s.open || len(c.receipts) != i+1 {
					t.Fatalf("step %d: unexpected result or world state: %+v", i+1, r)
				}
				// The player's own event, caused by the turn's tick.
				var advance, event Event
				events := 0
				for _, e := range c.History() {
					if e.Kind == "tick_advanced" && e.Tick == start+1 {
						advance = e
					}
					if e.RequestID == s.proposal.RequestID && e.ActorID == actor && e.Kind != "tick_advanced" {
						event = e
						events++
					}
				}
				payload := EventPayload{Target: door.Target}
				if s.kind == "actor_moved" {
					payload = EventPayload{Destination: pos}
				}
				if events != 1 || advance.Kind != "tick_advanced" || advance.Payload.Delta != 1 ||
					event.Sequence <= advance.Sequence || event.ParentID != advance.ID || event.Kind != s.kind ||
					event.Tick != start+1 || event.Engine != "spatial" || event.Payload != payload {
					t.Fatalf("step %d: incorrect causal events: %+v, %+v", i+1, advance, event)
				}
				if i == 0 {
					openResult = r
				}
				if s.x == 0 {
					if got := submitUnchanged(t, c, actor, closeDoor); got.Code != "doorway_occupied" {
						t.Fatalf("closed door on actor: %+v", got)
					}
				}
			}
			if r := submitUnchanged(t, c, actor, open); !reflect.DeepEqual(r, openResult) {
				t.Fatalf("late retry returned %+v, want %+v", r, openResult)
			}
			enter.Args.Direction = West
			if r := submitUnchanged(t, c, actor, enter); r.Code != "request_conflict" {
				t.Fatalf("accepted changed direction on retry: %+v", r)
			}
		})
	}
}

func TestTownMovementLimits(t *testing.T) {
	t.Parallel()
	c := fullTownCoordinator(t, 42)
	const actor = "town/player"
	// From (1,0) the north edge, east wall and diagonally adjacent door are all unreachable.
	if r := c.Submit(actor, spatialProposal(c, "north", ActionMove, ActionArgs{Direction: North})); r.Status != "accepted" {
		t.Fatal(r)
	}
	for _, tc := range []struct {
		actor  string
		action ActionKind
		args   ActionArgs
		code   string
	}{
		{actor, ActionMove, ActionArgs{Direction: North}, "movement_blocked"},
		{actor, ActionMove, ActionArgs{Direction: East}, "movement_blocked"},
		{actor, ActionMove, ActionArgs{Direction: "southeast"}, "invalid_request"},
		{actor, ActionMove, ActionArgs{Direction: West, Target: "town/object-2"}, "invalid_request"},
		{actor, ActionOpen, ActionArgs{Target: "town/door"}, "target_unavailable"},
		{actor, ActionOpen, ActionArgs{Target: "town/absent"}, "target_unavailable"},
		{actor, ActionOpen, ActionArgs{Target: "town/object-2"}, "target_unavailable"},
		{actor, ActionClose, ActionArgs{Target: "town/door", Direction: West}, "invalid_request"},
		{"town/object-1", ActionMove, ActionArgs{Direction: South}, "invalid_request"},
	} {
		r := submitUnchanged(t, c, tc.actor, spatialProposal(c, "rejected", tc.action, tc.args))
		if r.Status != "rejected" || r.Code != tc.code {
			t.Fatalf("%s %+v: %+v", tc.action, tc.args, r)
		}
	}
	south := spatialProposal(c, "south", ActionMove, ActionArgs{Direction: South})
	if r := c.Submit(actor, south); r.Status != "accepted" || c.town.Entities[actor].Placement.Cell.Y != 1 {
		t.Fatal(r)
	}
	c.clock.tick = math.MaxInt64
	if r := submitUnchanged(t, c, actor, spatialProposal(c, "overflow", ActionOpen, ActionArgs{Target: "town/door"})); r.Code != "resolution_failed" {
		t.Fatalf("expected clock overflow: %+v", r)
	}
}

func TestTownResidentAtDoor(t *testing.T) {
	t.Parallel()
	c := fullTownCoordinator(t, 42)
	const resident = "town/baker"
	c.town.Entities[resident] = c.town.Entities["town/player"]
	door := ActionArgs{Target: "town/door"}
	closeDoor := spatialProposal(c, "close", ActionClose, door)
	if r := submitUnchanged(t, c, resident, closeDoor); r.Code != "already_in_state" {
		t.Fatal(r)
	}
	if r := c.Submit(resident, spatialProposal(c, "open", ActionOpen, door)); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := c.Submit(resident, spatialProposal(c, "enter", ActionMove, ActionArgs{Direction: East})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := submitUnchanged(t, c, "town/player", closeDoor); r.Code != "doorway_occupied" {
		t.Fatalf("closed the door on another actor: %+v", r)
	}
}
