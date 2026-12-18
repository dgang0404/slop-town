// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"bytes"
	"maps"
	"reflect"
	"slices"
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
		Text:    "You are in the " + b.Workplace() + " doorway.\nYou are sitting down.\nA little of that relief lingers.\nYou hear rain.\nYou see the wooden spoon here.",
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
