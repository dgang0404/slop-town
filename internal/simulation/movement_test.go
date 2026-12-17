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

// fullTownCoordinator is the seed's full town on the default level.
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

func TestTownMovementLimits(t *testing.T) {
	t.Parallel()
	c := fullTownCoordinator(t, 42)
	const actor = "town/player"
	// At the street's north edge, up from the workplace's doorstep, the edge
	// and the workplace's door down the street are out of reach.
	for i := 0; ; i++ {
		if i > 60 {
			t.Fatal("no north edge")
		}
		if next, _ := c.town.stepFrom(c.town.Entities[actor].Placement.Cell, North); !c.town.isFloorCell(next) {
			break
		}
		if r := c.Submit(actor, spatialProposal(c, fmt.Sprint("north-", i), ActionMove, ActionArgs{Direction: North})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	top := c.town.Entities[actor].Placement.Cell.Y
	for _, tc := range []struct {
		actor  string
		action ActionKind
		args   ActionArgs
		code   string
	}{
		{actor, ActionMove, ActionArgs{Direction: North}, "movement_blocked"},
		{actor, ActionMove, ActionArgs{Direction: "southeast"}, "invalid_request"},
		{actor, ActionMove, ActionArgs{Direction: West, Target: "town/workplace-1/tool"}, "invalid_request"},
		{actor, ActionOpen, ActionArgs{Target: c.town.workplaceDoorID()}, "target_unavailable"},
		{actor, ActionOpen, ActionArgs{Target: "town/absent"}, "target_unavailable"},
		{actor, ActionOpen, ActionArgs{Target: "town/workplace-1/tool"}, "target_unavailable"},
		{actor, ActionClose, ActionArgs{Target: c.town.workplaceDoorID(), Direction: West}, "invalid_request"},
		{"town/workplace-1/supplies", ActionMove, ActionArgs{Direction: South}, "invalid_request"},
	} {
		r := submitUnchanged(t, c, tc.actor, spatialProposal(c, "rejected", tc.action, tc.args))
		if r.Status != "rejected" || r.Code != tc.code {
			t.Fatalf("%s %+v: %+v", tc.action, tc.args, r)
		}
	}
	south := spatialProposal(c, "south", ActionMove, ActionArgs{Direction: South})
	if r := c.Submit(actor, south); r.Status != "accepted" || c.town.Entities[actor].Placement.Cell.Y != top+1 {
		t.Fatal(r)
	}
	c.clock.tick = math.MaxInt64
	if r := submitUnchanged(t, c, actor, spatialProposal(c, "overflow", ActionOpen, ActionArgs{Target: c.town.workplaceDoorID()})); r.Code != "resolution_failed" {
		t.Fatalf("expected clock overflow: %+v", r)
	}
}
