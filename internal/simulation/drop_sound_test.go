// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestResidentDropsSpoonAroundCorner(t *testing.T) {
	retiredWithTheCorner(t)
	t.Parallel()
	const player, doorID = "town/player", "town/door"
	for _, tc := range []struct {
		name string
		open bool
	}{{"open doorway", true}, {"door opens after drop", false}} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := fullTown(TownSetup{Given: []GivenPerson{{Key: "customer"}}}).NewCoordinator(Scope{"town", "main"}, 42)
			if err != nil {
				t.Fatal(err)
			}
			b := c.town
			baker, porter, far, spoon := workerID(t, b, 0), workerID(t, b, 1), b.GivenID("customer"), b.startingUtensilID()
			door := b.Entities[doorID]
			door.Open = tc.open
			b.Entities[doorID] = door
			// Inside, round the corner from the door; outside by it; down the street.
			for id, xy := range map[string][2]int{baker: {3, 2}, player: {1, 1}, porter: {1, 1}, far: {0, 3}} {
				a := b.Entities[id]
				a.Placement = Placement{Cell: CellPosition{FloorID: b.FloorID, X: xy[0], Y: xy[1]}}
				b.Entities[id] = a
			}
			withTraits(b, baker, func(e *SpatialEntity) { e.Coordination = 1 }) // The deft set things down without a sound (coordination.go).
			item := b.Entities[spoon]
			item.Placement = Placement{HolderID: baker}
			b.Entities[spoon] = item
			if view, err := c.Observe(player); err != nil || view.hasTarget(baker) || view.hasTarget(spoon) {
				t.Fatal(view, err)
			}
			p := spatialProposal(c, "drop", ActionDrop, ActionArgs{Target: spoon})
			r := c.Submit(baker, p)
			if r.Status != "accepted" || !slices.Equal(r.Observation.Heard, []PerceptionKind{Clatter}) || c.town.Entities[doorID].Open != tc.open {
				t.Fatal(r)
			}
			if !tc.open { // The door opens just after: too late to hear the clatter through it.
				if r := c.Submit(player, spatialProposal(c, "open", ActionOpen, ActionArgs{Target: doorID})); r.Status != "accepted" {
					t.Fatal(r)
				}
			}
			drop := c.History()[1]
			var listeners []string
			for _, e := range c.History() {
				if e.Kind != "sound_heard" {
					continue
				}
				if e.ParentID != drop.ID || e.Payload != (EventPayload{Sound: Clatter}) {
					t.Fatal(e)
				}
				entry, ok := c.town.firsthandAt(e.ActorID, e.Sequence)
				if !ok || entry != (NotebookEntry{Tick: 1, SourceSequence: e.Sequence, Action: ActionListen, Sound: Clatter}) {
					t.Fatal(e.ActorID, entry)
				}
				listeners = append(listeners, e.ActorID)
			}
			want := []string{baker}
			if tc.open {
				want = []string{baker, player, porter}
			}
			slices.Sort(listeners)
			slices.Sort(want)
			if !slices.Equal(listeners, want) {
				t.Fatalf("heard by %v, want %v", listeners, want)
			}
			pages, err := c.Journal(player)
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, page := range pages {
				for _, o := range page.Observations {
					if o.Kind == Clatter {
						count++
					}
				}
				for _, sight := range page.Witnessed {
					if sight.Action == ActionDrop {
						t.Fatal("the listener identified an unseen drop", sight)
					}
				}
			}
			wantCount := 0
			if tc.open {
				wantCount = 1
			}
			if count != wantCount {
				t.Fatalf("journal recorded %d clatters, want %d", count, wantCount)
			}
			submitUnchanged(t, c, baker, p)
		})
	}
}

func TestImpactBelongsToTheDroppedItem(t *testing.T) {
	t.Parallel()
	const player, spoon, other = "town/player", "town/object-2", "town/other"
	c := fullTownCoordinator(t, 42) // town/object-2 is the bakery's spatula.
	item := c.town.Entities[spoon]
	if item.DropSound != Clatter {
		t.Fatal(item.Name, item.DropSound)
	}
	item.Placement = Placement{HolderID: player}
	c.town.Entities[spoon] = item
	item.DropSound = ""
	c.town.Entities[other] = item // Same visible name; only the original spoon clatters.
	for _, id := range []string{other, spoon} {
		r := c.Submit(player, spatialProposal(c, id, ActionDrop, ActionArgs{Target: id}))
		if r.Status != "accepted" || slices.Contains(r.Observation.Heard, Clatter) != (id == spoon) {
			t.Fatal(id, r)
		}
	}
}
