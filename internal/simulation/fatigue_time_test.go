// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// walkBackAndForth walks the player east through the bakery door and back,
// which covers four squares, carrying on from step from of the route, and returns the player afterwards.
func walkBackAndForth(t *testing.T, c *Coordinator, from, steps int) SpatialEntity {
	t.Helper()
	const player = "town/player"
	if !c.town.Entities["town/door"].Open {
		door := c.town.Entities["town/door"]
		door.Open = true
		c.town.Entities["town/door"] = door
	}
	dirs := []Direction{East, East, East, West, West, West}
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
	c, err := (TownSetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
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
	if me := c.town.Entities[player]; r.Status != "accepted" || me.EnduranceBouts != 1 || me.Fatigue != 0 || me.Strides != 0 {
		t.Fatal(r, me.EnduranceBouts, me.Fatigue, me.Strides)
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
	older, err := (TownSetup{Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = bakingOnTownTime
	if me := walkBackAndForth(t, older, 0, 5); me.Fatigue != fatigueLimit || me.Strides != 0 {
		t.Fatal(me.Fatigue, me.Strides)
	}
}

// The workers take one break during the working day, in the afternoon, and
// then sit down after closing.
func TestTheWorkersTireOverTheWorkingDay(t *testing.T) {
	t.Parallel()
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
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
	for _, id := range []string{"town/baker", "town/porter"} {
		ticks := rests[id]
		if len(ticks) != 2 || ticks[0] < 5*60 || ticks[0] >= 660 || ticks[1] < 660 {
			t.Fatal(id, ticks)
		}
	}
	if err := c.town.validateNotebooks(c.clock.Tick()); err != nil {
		t.Fatal(err)
	}
	// Before this step the workers stopped every few minutes.
	older, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	older.town.ClockRules = bakingOnTownTime
	waitUntilTick(t, older, 120)
	var early int
	for _, e := range older.History() {
		if e.Kind == "actor_rested" && e.ActorID != "town/player" {
			early++
		}
	}
	if early == 0 {
		t.Fatal("an older save's workers never rested")
	}
}
