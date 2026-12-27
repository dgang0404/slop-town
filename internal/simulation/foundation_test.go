// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// Even a passer the waiter is sure to notice need not end a wait.
func TestWaitsPassPeopleYouKnow(t *testing.T) {
	t.Parallel()
	for _, size := range []string{TownVillage, TownTown, TownLarge} {
		t.Run(size, func(t *testing.T) {
			c, err := fullTown(TownSetup{Town: size, Given: []GivenPerson{{Key: "passer"}}}).NewCoordinator(Scope{"town", "main"}, 42)
			if err != nil {
				t.Fatal(err)
			}
			b := c.town
			someone := b.GivenID("passer")
			at := b.streetEnd()
			moveTo(b, player, Placement{Cell: at})
			far, beside := at, at
			for y := range at.Y { // Squares of the street, however it bends: one next to them, and one some way off.
				for x := range 2 * (at.X + 1) {
					switch c := (CellPosition{FloorID: at.FloorID, X: x, Y: y}); {
					case !b.isFloorCell(c) || b.building(c) != "":
					case manhattanDistance(c, at) == 1:
						beside = c
					case manhattanDistance(c, at) == 6:
						far = c
					}
				}
			}
			for _, dir := range []Direction{North, East, South, West} {
				if c, ok := at.neighbor(dir); beside == at && ok && b.isFloorCell(c) {
					beside = c
				}
			}
			if beside == at || far == at {
				t.Fatal("nowhere to stand", at, beside, far)
			}
			moveTo(b, someone, Placement{Cell: beside})
			before := *b
			before.Entities = maps.Clone(b.Entities)
			moveTo(&before, someone, Placement{Cell: far})
			for _, rel := range []string{"stranger", "acquaintance", "family", "liked"} {
				waiter := b.Entities[player]
				waiter.Perception = maxPerception
				waiter.KnownBefore = nil
				if rel != "stranger" {
					waiter.KnownBefore = []string{someone}
				}
				waiter.Partner = ""
				waiter.Affection = nil
				if rel == "family" {
					waiter.Partner = someone
				}
				if rel == "liked" {
					waiter.Affection = map[string]int{someone: likedLevel}
				}
				b.Entities[player], before.Entities[player] = waiter, waiter
				scene, err := (State{Clock: c.clock, Town: b}).Scene(c.scope, player)
				if err != nil {
					t.Fatal(err)
				}
				stop, why := b.waitNoticed(&before, c.scope, player, nil, scene, b.now)
				if rel == "stranger" {
					if stop || why != "" {
						t.Fatalf("%s stopped wait: %q", rel, why)
					}
					for _, kind := range []string{"actors_conversed", CameToSee, "officer_came"} {
						events := []Event{{Kind: kind, ActorID: someone, Payload: EventPayload{Target: player}}}
						if ok, _ := b.waitNoticed(&before, c.scope, player, events, scene, b.now); !ok {
							t.Fatalf("%s did not stop wait for %s", kind, rel)
						}
					}
					continue
				}
				if stop || !strings.Contains(why, b.Entities[someone].Name) {
					t.Fatalf("%s passing beside you: %v %q", rel, stop, why)
				}
				_, line := b.continueWait(Proposal{Args: ActionArgs{Until: b.timeOfDay(b.now)}}, b.now, true, why)
				if !strings.HasPrefix(line, "\nIt is ") {
					t.Fatal("the hour waited for wasn't said", line)
				}
			}
		})
	}
}

// A town's workplace has a prep bench where the baker works,
// and kneading is offered and works beside it.
func TestThePrepBench(t *testing.T) {
	t.Parallel()
	c := townWith(t, stockedSeed(t), TownVillage, 0, -1, nil)
	b := c.town
	bench := b.Entities["town/workplace-1/bench"]
	if bench.Kind != Bench || bench.Placement.Cell != b.PrepCell || bench.Name == "" {
		t.Fatal("no prep bench", bench)
	}
	beside := b.PrepCell
	beside.Y++
	if !b.isFloorCell(beside) || b.Cells[beside.Y][beside.X].SpaceID != b.InteriorID {
		beside.Y -= 2
	}
	moveTo(b, player, Placement{Cell: beside})
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == ActionWork }) {
		t.Fatal("kneading isn't offered beside the bench")
	}
	if r := c.Submit(player, spatialProposal(c, "knead", ActionWork, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
	b.Entities["town/workplace-1/bench"] = func(e SpatialEntity) SpatialEntity { e.Placement.Cell = beside; return e }(bench)
	if err := b.Validate(); err == nil {
		t.Fatal("a bench away from the prep bench's place was accepted")
	}
}
