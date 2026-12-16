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
	crateID  = "town/workplace-1/supplies"
	spoonID  = "town/workplace-1/tool"
)

func doorName(b *Town) string    { return b.Entities[b.workplaceDoorID()].Name }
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
