// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

// workersAtBreak is a full town whose two workers are worn out on the
// workplace's floor during their shift, two and three squares from its
// resting place (restCell, workplace_floor.go). Each can either rest where
// they stand or step toward it, and neither has used their rest-place
// stream yet. The walk inside is short, so the tiredness is put on them.
func workersAtBreak(t *testing.T) (*Coordinator, []string) {
	t.Helper()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	rest := c.town.restCell()
	workers := []string{workerID(t, c.town, 0), workerID(t, c.town, 1)}
	for i, id := range workers {
		var at Placement
		for y, row := range c.town.workplaceEntry().Cells {
			for x := range row {
				cell := CellPosition{FloorID: rest.FloorID, X: x, Y: y}
				if at.Cell.FloorID == "" && c.town.isFloorCell(cell) && manhattanDistance(cell, rest) == 2+i {
					at = Placement{Cell: cell}
				}
			}
		}
		if at.Cell.FloorID == "" {
			t.Fatal("no square that far from the resting place", rest)
		}
		putAt(c, id, at, false)
		worker := c.town.Entities[id]
		worker.Fatigue = fatigueLimit
		c.town.Entities[id] = worker
		local := id[strings.LastIndex(id, "/")+1:]
		if _, station := c.town.shiftStation(id, c.clock.Tick()+1); station == "" || c.clock.draws["rest-place/"+local] != 0 {
			t.Fatalf("%s is off shift or has already chosen: %q", id, station)
		}
	}
	return c, workers
}

func restStream(id string) string { return "rest-place/" + id[strings.LastIndex(id, "/")+1:] }

// The same draw and a different nature give a different choice: each
// worker's leaning is set just above their draw (they rest where they are)
// and then at it (they walk to the back and rest there).
func TestPersonalityChangesTheChoice(t *testing.T) {
	t.Parallel()
	c, workers := workersAtBreak(t)
	values := make(map[string]uint64)
	first := len(c.events)
	if r := c.Submit("town/player", spatialProposal(c, "break", ActionWait, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
	for _, e := range c.events[first:] {
		if e.Kind == "rest_place_chosen" {
			values[e.ActorID] = e.Payload.Value
		}
	}
	for _, id := range workers {
		if v, ok := values[id]; !ok || v < 1 || v > 98 {
			t.Fatalf("%s: draw %d (%v) leaves no room for both leanings", id, v, ok)
		}
	}
	t.Logf("seed 42 draws: %v", values)
	for _, sit := range []bool{true, false} {
		c, workers := workersAtBreak(t)
		rest := c.town.restCell()
		starts := make(map[string]CellPosition)
		for _, id := range workers {
			worker := c.town.Entities[id]
			worker.RestInPlacePercent = int(values[id])
			if sit {
				worker.RestInPlacePercent++
			}
			c.town.Entities[id] = worker
			starts[id] = worker.Placement.Cell
		}
		first := len(c.events)
		wait := spatialProposal(c, "break", ActionWait, ActionArgs{})
		r := c.Submit("town/player", wait)
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		for _, id := range workers {
			var choice, action Event
			for i, e := range c.events[first:] {
				if e.ActorID == id && e.Kind == "rest_place_chosen" {
					choice, action = e, c.events[first+i+1]
				}
			}
			worker := c.town.Entities[id]
			at := worker.Placement.Cell
			if choice.Engine != "personality" || choice.Payload.Stream != restStream(id) || choice.Payload.Value != values[id] ||
				choice.ParentID != c.events[first+1].ID || action.ParentID != choice.ID || action.ActorID != id || c.clock.draws[restStream(id)] != 1 {
				t.Fatalf("wrong decision or effect for %s: %+v, %+v", id, choice, action)
			}
			if sit {
				if !worker.Seated || worker.SeekingRestSpot || worker.Fatigue != 0 || at != starts[id] || action.Kind != "actor_rested" || choice.Payload.Destination != at {
					t.Fatalf("%s should sit in place: %+v, %+v", id, worker, choice)
				}
			} else if worker.Seated || !worker.SeekingRestSpot || at == starts[id] || action.Kind != "actor_moved" || choice.Payload.Destination != rest {
				t.Fatalf("%s should walk to the back: %+v, %+v", id, worker, choice)
			}
		}
		if got := submitUnchanged(t, c, "town/player", wait); !reflect.DeepEqual(got, r) {
			t.Fatal("retry changed the outcome")
		}
		if sit {
			continue
		}
		for tick := 1; tick <= 6; tick++ {
			if got := c.Submit("town/player", spatialProposal(c, fmt.Sprint("after", tick), ActionWait, ActionArgs{})); got.Status != "accepted" {
				t.Fatal(got)
			}
		}
		for _, id := range workers {
			worker := c.town.Entities[id]
			if !worker.Seated || worker.SeekingRestSpot || worker.Placement.Cell != rest || c.clock.draws[restStream(id)] != 1 {
				t.Fatalf("%s did not finish the chosen break: %+v", id, worker)
			}
		}
	}
}

func TestPersonalityDrawFailureIsAtomic(t *testing.T) {
	t.Parallel()
	c, workers := workersAtBreak(t)
	c.clock.draws[restStream(workers[1])] = math.MaxUint64
	r := submitUnchanged(t, c, "town/player", spatialProposal(c, "break", ActionWait, ActionArgs{}))
	if r.Code != "resolution_failed" || c.clock.draws[restStream(workers[0])] != 0 {
		t.Fatal(r)
	}
}

func TestRestPreferenceNeedsTwoAvailablePlaces(t *testing.T) {
	t.Parallel()
	for _, atBack := range []bool{false, true} {
		c, workers := workersAtBreak(t)
		b, id := c.town, workers[0]
		actor := b.Entities[id]
		at := actor.Placement.Cell
		if atBack { // Already at the resting place.
			actor.Placement.Cell = b.restCell()
			b.Entities[id] = actor
		} else { // Walled in where they stand (workplace_floor.go).
			for _, dir := range []Direction{North, East, South, West} {
				if next, ok := at.neighbor(dir); ok && b.isFloorCell(next) {
					b.workplaceEntry().Cells[next.Y][next.X].Wall = true
				}
			}
		}
		effect, choice, err := b.residentTurn(c.scope, id[strings.LastIndex(id, "/")+1:], c.clock)
		if err != nil || effect.kind != "actor_rested" || choice != nil || c.clock.draws[restStream(id)] != 0 {
			t.Fatalf("expected rest without a draw, got %+v, %+v, %v", effect, choice, err)
		}
	}
}

func TestRestoreInvalidRestPreference(t *testing.T) {
	t.Parallel()
	c, workers := workersAtBreak(t)
	if data, err := c.town.Snapshot(); err != nil {
		t.Fatal(err)
	} else if _, err := RestoreTown(data, c.scope.WorldID, c.clock); err != nil {
		t.Fatal("refused the tired workers themselves:", err)
	}
	for _, n := range []int{0, 100} {
		worker := c.town.Entities[workers[1]]
		worker.RestInPlacePercent = n
		c.town.Entities[workers[1]] = worker
		data, err := c.town.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, c.scope.WorldID, c.clock); err == nil {
			t.Fatalf("accepted invalid preference %d", n)
		}
	}
}
