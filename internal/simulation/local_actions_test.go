// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestLocalActionsFollowReachAndSight(t *testing.T) {
	t.Parallel()
	var s Scene
	s.ObserverID = "observer"
	s.Self.Cell = CellPosition{FloorID: "street", X: 6, Y: 5}
	s.Targets = []ObservedTarget{{Ref: "far", Name: "door"}, {Ref: "near", Name: "River"}, {Ref: "carried", Name: "pen"}, {Ref: "other", Name: "window"}}
	s.Details = map[string]VisibleDetail{
		"far":     {Cell: CellPosition{FloorID: "street", X: 4, Y: 4}},
		"near":    {Cell: CellPosition{FloorID: "street", X: 5, Y: 5}},
		"carried": {Holder: s.ObserverID},
		"other":   {Cell: CellPosition{FloorID: "street", X: 5, Y: 4}},
	}
	opts := []ActionOption{
		{ActionGive, ActionArgs{Target: "pen", Container: "River"}},
		{ActionApproach, ActionArgs{Target: "door"}},
		{ActionExamine, ActionArgs{Target: "window"}},
		{ActionExamine, ActionArgs{Target: "hidden"}},
		{"custom", ActionArgs{Target: "River"}},
	}
	got := s.LocalActions(nil, opts)
	if len(got) != 4 || got[0].Name != "pen" || !got[0].InReach || got[1].Name != "River" || !got[1].InReach || got[2].Name != "window" || got[2].InReach || got[3].Name != "door" || got[3].InReach || !slices.Equal(got[1].Options, []ActionOption{opts[0], opts[4]}) {
		t.Fatal(got)
	}
}

func TestLocalActionsForBothObservers(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	ids := []string{"town/player", workerID(t, b, 1)}
	for _, id := range ids {
		moveTo(b, id, Placement{Cell: b.dutySpot("supplies")})
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep = false })
	}
	for i, id := range ids {
		scene, err := c.Scene(id)
		if err != nil {
			t.Fatal(err)
		}
		opts, err := c.AvailableActions(id)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, target := range scene.LocalActions(b, opts) {
			if !scene.hasTarget(target.Ref) {
				t.Fatal("unseen", target)
			}
			if target.Ref == ids[1-i] && target.InReach {
				found = true
			}
		}
		if !found {
			t.Fatal(id, "missing neighbour")
		}
	}
}
