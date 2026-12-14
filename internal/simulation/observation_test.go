// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func currentView(t *testing.T, c *Coordinator, actor string) Observation {
	t.Helper()
	clock, history, receipts := snapshot(t, c.clock), c.History(), maps.Clone(c.receipts)
	view, err := c.Observe(actor)
	if err != nil || view.ObserverID != actor || view.Scope != c.scope {
		t.Fatalf("invalid observation %+v, %v", view, err)
	}
	if !bytes.Equal(clock, snapshot(t, c.clock)) || !reflect.DeepEqual(history, c.History()) || !maps.Equal(receipts, c.receipts) {
		t.Fatal("observing changed time, randomness, events or receipts")
	}
	return view
}

func TestJournalReadsPersonalPerceptionsFromVersionOne(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	memory := journalMemory{latest: make(map[string]recordedSighting)}
	spoon := ObservedTarget{Ref: spoonID, Name: "wooden spoon"}
	view := Observation{
		Text:    "You are in the bakery doorway.\nYou are sitting down.\nA little of that relief lingers.\nYou hear rain.\nYou see the wooden spoon here.",
		Targets: []ObservedTarget{spoon},
	}
	place, changes, seen := memory.observe(b, view, 0)
	want := []JournalObservation{
		{Kind: SittingDown, Text: "You are sitting down."},
		{Kind: LingeringRelief, Text: "A little of that relief lingers."},
		{Text: "You hear rain."},
	}
	wantDiscovery := Discovery{Target: spoon, Label: spoon.Name, Location: LocationHere, Text: "You see the wooden spoon here."}
	if place.Kind != InWorkplaceDoorway || !slices.Equal(changes, want) || !slices.Equal(seen, []Discovery{wantDiscovery}) {
		t.Fatal(place, changes, seen)
	}
	if _, changes, seen = memory.observe(b, view, 1); len(changes) != 0 || len(seen) != 0 {
		t.Fatal(changes, seen)
	}
}

func TestMatchingTargets(t *testing.T) {
	t.Parallel()
	wood := ObservedTarget{Ref: "wood", Name: "polished Wooden Spoon"}
	metal := ObservedTarget{Ref: "metal", Name: "metal spoon"}
	plain := ObservedTarget{Ref: "plain", Name: "spoon"}
	view := Observation{Targets: []ObservedTarget{wood, metal}}
	for query, want := range map[string][]ObservedTarget{
		"wooden spoon": {wood}, "spoon": {wood, metal}, "woo": nil, "oo": nil, "": nil,
	} {
		if got := view.MatchingTargets(query); !slices.Equal(got, want) {
			t.Errorf("%q matched %v, want %v", query, got, want)
		}
	}
	view.Targets = append(view.Targets, plain)
	if got := view.MatchingTargets("spoon"); !slices.Equal(got, []ObservedTarget{plain}) {
		t.Fatalf("exact name did not take priority: %v", got)
	}
}

func TestNamedActionKeepsObservedReference(t *testing.T) {
	t.Parallel()
	c := townCoordinator(t, 42)
	const other = "town/other-spoon"
	spoon := c.town.Entities[spoonID]
	spoon.Name = "metal spoon"
	spoon.Placement = c.town.Entities[playerID].Placement
	c.town.Entities[other] = spoon
	p := spatialProposal(c, "pickup", ActionTake, ActionArgs{Target: "spoon"})
	p.ByName = true
	// The originally observed spoon is now inside a closed crate. Only the
	// other spoon matches the name at submission.
	p.Observed = NameBindings{Target: spoonID}
	if r := submitUnchanged(t, c, playerID, p); r.Code != "target_unavailable" {
		t.Fatalf("named action switched targets: %+v", r)
	}
	p.Observed.Target = other
	r := c.Submit(playerID, p)
	if r.Status != "accepted" || r.SelectedTarget != other {
		t.Fatalf("unexpected selected target: %+v", r)
	}
	p.Observed = NameBindings{}
	if retry := submitUnchanged(t, c, playerID, p); !reflect.DeepEqual(retry, r) {
		t.Fatalf("retry lost the original selection: %+v", retry)
	}
	enterWorkplace(t, c, playerID)
	commitTownAction(t, c, playerID, ActionOpen, ActionArgs{Target: crateID})
	put := spatialProposal(c, "put", ActionPut, ActionArgs{Target: "metal spoon", Container: "crate"})
	put.ByName = true
	put.Observed = NameBindings{Target: other, Container: "town/old-crate"}
	if r := submitUnchanged(t, c, playerID, put); r.Code != "target_unavailable" {
		t.Fatalf("named action switched containers: %+v", r)
	}
}

func TestTownObservationWalkthrough(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		seed int64
		row  int
	}{{42, 1}, {43, 2}} {
		t.Run(fmt.Sprint(tc.seed), func(t *testing.T) {
			c := townCoordinator(t, tc.seed)
			door, crate, spoon := ActionArgs{Target: doorID}, ActionArgs{Target: crateID}, ActionArgs{Target: spoonID}
			view := currentView(t, c, playerID)
			tile := func(x, y int) string {
				return strings.Fields(strings.Split(view.Grid, "\n")[y])[x]
			}
			entrance, holder, utensil := doorName(c.town), holderName(c.town), utensilName(c.town)
			if view.hasTarget(crateID) || view.hasTarget(spoonID) || !view.hasTarget(doorID) ||
				strings.Contains(view.Text, holder) || strings.Contains(view.Text, utensil) ||
				!strings.Contains(view.Text, "closed "+entrance) || tile(2, tc.row) != "+" || tile(3, tc.row-1) != "?" {
				t.Fatalf("unexpected street scene %+v", view)
			}
			step := func(action ActionKind, args ActionArgs) {
				t.Helper()
				_, r := commitTownAction(t, c, playerID, action, args)
				view = r.Observation
				if fresh := currentView(t, c, playerID); !reflect.DeepEqual(view, fresh) {
					t.Fatalf("action and observation disagree: %+v, %+v", view, fresh)
				}
			}
			step(ActionOpen, door)
			if tile(3, tc.row) != "." {
				t.Fatalf("open doorway did not reveal the floor: %s", view.Grid)
			}
			step(ActionMove, ActionArgs{Direction: East})
			if !strings.Contains(view.Text, "in the bakery doorway") {
				t.Fatalf("unexpected doorway view: %s", view.Text)
			}
			step(ActionMove, ActionArgs{Direction: East})
			if !view.hasTarget(crateID) || view.hasTarget(spoonID) || tile(3, tc.row-1) != "C" ||
				!strings.Contains(view.Text, "closed "+holder+" to the north") || strings.Contains(view.Text, utensil) {
				t.Fatalf("unexpected view beside the crate %+v", view)
			}
			step(ActionOpen, crate)
			if !view.hasTarget(spoonID) || tile(3, tc.row-1) != "c*" || !strings.Contains(view.Text, utensil+" in the "+holder) {
				t.Fatalf("opening the lid did not reveal the spoon %+v", view)
			}
			step(ActionTake, spoon)
			step(ActionClose, crate)
			step(ActionMove, ActionArgs{Direction: West})
			step(ActionMove, ActionArgs{Direction: West})
			step(ActionClose, door)
			if !view.hasTarget(spoonID) || !strings.Contains(view.Text, "carry the "+utensil) ||
				view.hasTarget(crateID) || strings.Contains(view.Text, holder) || tile(3, tc.row-1) != "?" ||
				strings.Contains(view.Grid, "*") {
				t.Fatalf("unexpected return to the street %+v", view)
			}
			hidden := rejectTownAction(t, c, playerID, ActionOpen, crate, "target_unavailable")
			missing := rejectTownAction(t, c, playerID, ActionOpen, ActionArgs{Target: "town/absent"}, "target_unavailable")
			if !reflect.DeepEqual(hidden, missing) {
				t.Fatal("stale visible reference disclosed a hidden crate")
			}
			step(ActionDrop, spoon)
			if !view.hasTarget(spoonID) || tile(1, tc.row) != "@*" || !strings.Contains(view.Text, utensil+" here") {
				t.Fatalf("unexpected dropped spoon %+v", view)
			}
		})
	}
}

func TestTownObservationIsActorScoped(t *testing.T) {
	t.Parallel()
	c := townCoordinator(t, 42)
	const bakerID = "town/baker"
	c.town.Entities[bakerID] = SpatialEntity{Name: "baker", Kind: Actor, Placement: Placement{Cell: CellPosition{c.town.FloorID, 3, 1}}}
	_, opened := commitTownAction(t, c, bakerID, ActionOpen, ActionArgs{Target: crateID})
	outside := currentView(t, c, playerID)
	if !opened.Observation.hasTarget(spoonID) || outside.hasTarget(spoonID) || outside.hasTarget(bakerID) {
		t.Fatal("actors on opposite sides of the closed door shared a view")
	}
	// The returned slice must not give a caller a way to rewrite the saved receipt.
	p, taken := commitTownAction(t, c, bakerID, ActionTake, ActionArgs{Target: spoonID})
	taken.Observation.Targets[0].Ref = "corrupt"
	if retry := c.Submit(bakerID, p); retry.Observation.hasTarget("corrupt") {
		t.Fatal("caller changed the original receipt")
	}
	enterWorkplace(t, c, playerID)
	inside := currentView(t, c, playerID)
	if !inside.hasTarget(bakerID) || inside.hasTarget(spoonID) || strings.Contains(inside.Text, "spoon") {
		t.Fatalf("another actor's inventory leaked %+v", inside)
	}
	if _, err := c.Observe(crateID); err == nil {
		t.Fatal("a crate observed the scene")
	}
}

func TestTownActionsAreActorScoped(t *testing.T) {
	t.Parallel()
	c := townCoordinator(t, 42)
	const baker = "town/baker"
	b := c.town
	b.Entities[baker] = SpatialEntity{Name: "baker", Kind: Actor, Placement: b.Entities[crateID].Placement}
	commitTownAction(t, c, baker, ActionOpen, ActionArgs{Target: crateID})
	actions := func(actor string) []ActionOption {
		t.Helper()
		got, err := c.AvailableActions(actor)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	take := ActionOption{ActionTake, ActionArgs{Target: utensilName(b)}}
	if !slices.Contains(actions(baker), take) || slices.Contains(actions(playerID), take) {
		t.Fatal("the baker alone can reach the spoon from inside the closed bakery")
	}
	enterWorkplace(t, c, playerID)
	if !slices.Contains(actions(playerID), take) {
		t.Fatal("the player beside the open crate should be able to take the spoon")
	}
	commitTownAction(t, c, baker, ActionTake, ActionArgs{Target: spoonID})
	drop := ActionOption{ActionDrop, take.Args}
	if !slices.Contains(actions(baker), drop) {
		t.Fatal("the baker cannot drop the carried spoon")
	}
	for _, option := range actions(playerID) {
		if option.Args.Target == take.Args.Target {
			t.Fatalf("another actor's inventory appeared in the player's choices: %+v", option)
		}
	}
	// The previously offered command is validated against the new scene.
	p := spatialProposal(c, "take-after-baker", take.Action, take.Args)
	p.ByName = true
	if r := submitUnchanged(t, c, playerID, p); r.Code != "target_unavailable" {
		t.Fatalf("stale command returned %+v", r)
	}
}

func TestTownObservationSightLines(t *testing.T) {
	t.Parallel()
	opaque := make(cellMask, roomHeight)
	for y := range opaque {
		opaque[y] = make([]bool, roomWidth)
	}
	opaque[0][1], opaque[1][0] = true, true
	if opaque.canSee(0, 0, 1, 1) || opaque.canSee(1, 1, 0, 0) || opaque.canSee(0, 0, 2, 2) {
		t.Fatal("sight crossed touching opaque corners")
	}
	opaque[1][0] = false
	if !opaque.canSee(0, 0, 1, 1) || !opaque.canSee(1, 1, 0, 0) {
		t.Fatal("one opaque corner hid the open diagonal")
	}
	if !opaque.canSee(0, 0, 1, 0) || opaque.canSee(0, 0, 3, 0) || opaque.canSee(0, 0, 3, 1) {
		t.Fatal("opaque cell should be visible and block sight beyond it")
	}
}
