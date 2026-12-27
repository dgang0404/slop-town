// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"sync"
	"testing"
)

// walkBackAndForth walks the player three squares east along the street and
// back, carrying on from step from of the route, and returns the player
// afterwards.
func walkBackAndForth(t *testing.T, c *Coordinator, from, steps int) SpatialEntity {
	t.Helper()
	const player = "town/player"
	dirs := walkLine(t, c)
	if from == 0 && c.town.Entities[player].Walking > 0 {
		withTraits(c.town, player, func(e *SpatialEntity) { e.Walking = middleWalking }) // Tired in sixty steps.
	}
	for i := range steps {
		r := c.Submit(player, spatialProposal(c, fmt.Sprint("walk-", c.clock.Tick()), ActionMove, ActionArgs{Direction: dirs[(from+i)%len(dirs)]}))
		if r.Status != "accepted" {
			t.Fatal(i, r)
		}
	}
	return c.town.Entities[player]
}

// On town time twelve steps raise fatigue by one level, so about an hour of
// walking tires someone out instead of five steps.
func TestFatigueBuildsOverAnHourOfWalking(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if c.town.ClockRules != latestClockRules || c.town.stridesPerLevel() != 12 {
		t.Fatal(c.town.ClockRules)
	}
	me := walkBackAndForth(t, c, 0, 5)
	if me.Fatigue != 0 || me.Strides != 5 {
		t.Fatal(me.Fatigue, me.Strides)
	}
	if view, _ := c.Scene(player); view.Self.Condition == TiredLegs {
		t.Fatal("tired after five steps")
	}
	// The steps toward the next level survive a save.
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal(err)
	}
	me = walkBackAndForth(t, c, 5, 54)
	if me.Fatigue != fatigueLimit-1 || me.Strides != 11 {
		t.Fatal(me.Fatigue, me.Strides)
	}
	me = walkBackAndForth(t, c, 59, 1)
	view, err := c.Scene(player)
	if err != nil || me.Fatigue != fatigueLimit || me.Strides != 0 || view.Self.Condition != TiredLegs {
		t.Fatal(me.Fatigue, me.Strides, view.Self, err)
	}
	// Resting after the long walk still trains endurance and clears the steps.
	r := c.Submit(player, spatialProposal(c, "rest", ActionRest, ActionArgs{}))
	if me := c.town.Entities[player]; r.Status != "accepted" || me.WalkingPractice != 1 || me.Fatigue != 0 || me.Strides != 0 {
		t.Fatal(r, me.WalkingPractice, me.Fatigue, me.Strides)
	}
	// Impossible step counts are rejected.
	for _, damage := range []func(*SpatialEntity){
		func(e *SpatialEntity) { e.Strides = 12 },
		func(e *SpatialEntity) { e.Strides = -1 },
		func(e *SpatialEntity) { e.Seated, e.Strides = true, 3 },
		func(e *SpatialEntity) { e.Fatigue, e.Strides = fatigueLimit, 3 },
	} {
		dup := *c.town
		dup.Entities = map[string]SpatialEntity{}
		for id, e := range c.town.Entities {
			dup.Entities[id] = e
		}
		e := dup.Entities[player]
		damage(&e)
		dup.Entities[player] = e
		data, err := dup.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := RestoreTown(data, "town", c.clock); err == nil {
			t.Fatal("restored impossible strides", e.Strides, e.Fatigue, e.Seated)
		}
	}

	// A minute-clock save from before this step tires after five steps.
	older, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = bakingOnTownTime
	if me := walkBackAndForth(t, older, 0, 5); me.Fatigue != fatigueLimit || me.Strides != 0 {
		t.Fatal(me.Fatigue, me.Strides)
	}
}

// The workers keep to an hour at each station (livedin.go), which doesn't
// tire them enough to need a break in the working day. (They used to sit
// down in the back once the place closed; now they go home.)
func TestTheWorkersTireOverTheWorkingDay(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	waitUntilTick(t, c, 720)
	rests := map[string][]int64{}
	for _, e := range c.History() {
		if e.Kind == "actor_rested" && e.ActorID != "town/player" {
			rests[e.ActorID] = append(rests[e.ActorID], e.Tick)
		}
	}
	for _, id := range []string{workerID(t, c.town, 0), workerID(t, c.town, 1)} {
		ticks := rests[id]
		for _, tick := range ticks {
			if c.town.workplaceOpen(tick) {
				t.Fatal(id, "needed a break in the working day", ticks)
			}
		}
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
}

// walkLines is each test town's line to pace: three squares one way and back.
var walkLines sync.Map

// walkLine is the line the player paces, from where they first stood: the
// first way along the street with three open squares, whatever the seed's
// street looks like (varied layouts).
func walkLine(t *testing.T, c *Coordinator) []Direction {
	t.Helper()
	if dirs, ok := walkLines.Load(c); ok {
		return dirs.([]Direction)
	}
	goOutOfDoors(t, c)
	start := c.town.Entities["town/player"].Placement.Cell
	for _, pair := range [][2]Direction{{East, West}, {West, East}, {South, North}, {North, South}} {
		at, open := start, true
		for range 3 {
			next, _ := c.town.stepFrom(at, pair[0])
			if !c.town.isFloorCell(next) || c.town.frontDoorway(next) || doorOn(c.town, next) {
				open = false
				break
			}
			at = next
		}
		if open {
			dirs := []Direction{pair[0], pair[0], pair[0], pair[1], pair[1], pair[1]}
			walkLines.Store(c, dirs)
			return dirs
		}
	}
	t.Fatal("no three open squares in a line from", start)
	return nil
}

// doorOn is whether a door stands on a square: a building's, not the street.
func doorOn(b *Town, at CellPosition) bool {
	_, ok := b.doorAt(at)
	return ok
}
