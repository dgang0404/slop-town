// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// An animal and a bug that were seen show on the map where they were seen,
// and only while the sighting lasts.
func TestSightingsShowOnTheMap(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	moveTo(b, me, Placement{Cell: b.Homes[0].Outside})
	at := b.Entities[me].Placement.Cell
	spot := b.wildSpot(me, at, "fox")
	if spot == at || spot.FloorID != at.FloorID || b.grid(at.FloorID)[spot.Y][spot.X].Wall {
		t.Fatal("the fox stands on the watcher's square or a wall", spot)
	}
	withTraits(b, me, func(e *SpatialEntity) {
		e.Watch = &WildWatch{Kind: "fox", Floor: at.FloorID, At: b.now, Spot: &spot}
		e.Collecting = &BugCatch{Seen: b.Bugs[0].ID, At: at, Until: b.now + 2}
	})
	find := func() (fox, bug bool) {
		squares, err := c.Squares(me)
		if err != nil {
			t.Fatal(err)
		}
		if err := squares.validSquareView(); err != nil {
			t.Fatal(err)
		}
		for _, row := range squares.Squares {
			for _, sq := range row {
				for _, th := range sq.Things {
					fox = fox || th.Kind == SightAnimal && th.Detail == "fox"
					bug = bug || th.Kind == SightBug && th.Name == b.Bugs[0].Name
				}
			}
		}
		return
	}
	scene, err := c.Scene(me)
	if err != nil {
		t.Fatal(err)
	}
	if fox, bug := find(); !bug || len(scene.Sightings) == 0 || fox != (scene.Sightings[0].Kind == SightAnimal) {
		t.Fatal("not on the map", fox, bug, scene.Sightings)
	}
	b.now += wildWatchGap + 1
	if fox, bug := find(); fox || bug {
		t.Fatal("still on the map after it's gone", fox, bug)
	}
}

// A bug let go stays on the map where it was let go, a little while.
func TestABugLetGoStaysOnTheMap(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	moveTo(b, me, Placement{Cell: b.Homes[0].Outside})
	key := b.Bugs[0].ID
	withTraits(b, me, func(e *SpatialEntity) { e.Collecting = &BugCatch{Caught: key} })
	effect, fail := b.bugAction(me, "let go")
	if fail != nil {
		t.Fatal(fail)
	}
	b.Entities[me] = effect.entity
	at := b.Entities[me].Placement.Cell
	seen := func() []Sighting {
		scene, err := c.Scene(me)
		if err != nil {
			t.Fatal(err)
		}
		return scene.Sightings
	}
	if got := seen(); len(got) != 1 || got[0].Kind != SightBug || got[0].Cell != at {
		t.Fatal("the bug let go isn't on the map", got)
	}
	b.now = b.Entities[me].Collecting.Until + 1
	if got := seen(); len(got) != 0 {
		t.Fatal("still there after it's gone", got)
	}
}
