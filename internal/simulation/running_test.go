// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// paces goes back and forth along the street and counts squares and minutes.
func paces(t *testing.T, c *Coordinator, me string, minutes int, until func() bool) (squares, spent int) {
	t.Helper()
	dir := East
	for n := 0; spent < minutes && !until(); n++ {
		from := c.town.Entities[me].Placement.Cell
		r := walkTurnOf(t, c, me, n, ActionMove, ActionArgs{Direction: dir})
		if r.Status != "accepted" {
			if dir = opposite(dir); n > 4*minutes {
				t.Fatal("stuck: ", r.Message)
			}
			continue
		}
		spent++
		squares += manhattanDistance(from, c.town.Entities[me].Placement.Cell)
	}
	return squares, spent
}

func opposite(d Direction) Direction {
	if d == East {
		return West
	}
	return East
}

func never() bool { return false }

func TestRunningGoesFurtherAndTiresSooner(t *testing.T) {
	c, me, _ := walkers(t)
	walked, _ := paces(t, c, me, 5, never)
	tiredWalking := c.town.stepsSinceRest(c.town.Entities[me])

	c, me, _ = walkers(t)
	if r := walkTurnOf(t, c, me, 500, ActionRun, ActionArgs{}); r.Status != "accepted" || !c.town.runs(me) {
		t.Fatal(r.Message)
	}
	if r := walkTurnOf(t, c, me, 501, ActionRun, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("started twice")
	}
	ran, _ := paces(t, c, me, 5, never)
	tiredRunning := c.town.stepsSinceRest(c.town.Entities[me])
	if ran < walked*3/2 || tiredRunning < tiredWalking*2 {
		t.Fatal("walked", walked, tiredWalking, "ran", ran, tiredRunning)
	}
	if !restores(t, c.town, c) {
		t.Fatal("a runner isn't kept")
	}
	if r := walkTurnOf(t, c, me, 502, ActionRun, ActionArgs{Body: "stop"}); r.Status != "accepted" || c.town.runs(me) {
		t.Fatal(r.Message)
	}
}

// A run ends by itself: worn out, or indoors. The fit last longer.
func TestARunEnds(t *testing.T) {
	last := map[int]int{}
	for _, level := range []int{middleWalking, maxWalking} {
		c, me, _ := walkers(t)
		withTraits(c.town, me, func(e *SpatialEntity) { e.Walking, e.WalkingPractice, e.WalkedCells = level, 0, 0 })
		walkTurnOf(t, c, me, 500, ActionRun, ActionArgs{})
		_, last[level] = paces(t, c, me, 60, func() bool { return !c.town.Entities[me].Running })
		if c.town.Entities[me].Running || last[level] < 4 {
			t.Fatal("ran for", last[level])
		}
		if r := walkTurnOf(t, c, me, 501, ActionRun, ActionArgs{}); r.Status == "accepted" {
			t.Fatal("ran on, worn out")
		}
	}
	t.Log("minutes run, by fitness:", last)
	if last[maxWalking] <= last[middleWalking] {
		t.Fatal("being fit made no difference", last)
	}

	c, me, _ := walkers(t)
	walkTurnOf(t, c, me, 500, ActionRun, ActionArgs{})
	for n := range 40 {
		if c.town.building(c.town.Entities[me].Placement.Cell) != "" {
			break
		}
		walkTurnOf(t, c, me, 600+n, ActionGoHome, ActionArgs{})
	}
	if c.town.building(c.town.Entities[me].Placement.Cell) == "" || c.town.Entities[me].Running {
		t.Fatal("still running, at home")
	}
	if r := walkTurnOf(t, c, me, 700, ActionRun, ActionArgs{}); r.Status == "accepted" {
		t.Fatal("ran indoors")
	}
}

func TestRunningTogether(t *testing.T) {
	yes, no := false, false
	for strength := 1; strength <= 10 && (!yes || !no); strength++ {
		c, me, other := walkers(t)
		b := c.town
		withTraits(b, other, func(e *SpatialEntity) { e.Strength = strength })
		for range 5 {
			if b.walkAnswer(other, me, true) == "yes" {
				break
			}
			c.clock.tick += 60
			b.now = c.clock.tick
		}
		if !b.mayAskToWalk(me, other) {
			continue
		}
		want := b.walkAnswer(other, me, true)
		r := walkTurnOf(t, c, me, 0, ActionWalkWith, ActionArgs{Target: other, Body: "run"})
		if r.Status != "accepted" || c.town.runs(other) != (want == "yes") || c.town.runs(me) != (want == "yes") {
			t.Fatal("said", want, r.Message)
		}
		if no = no || want != "yes"; want != "yes" {
			continue
		}
		yes = true
		beside, steps := 0, 0
		dir := East
		for n := 1; n < 12 && c.town.Entities[me].WalkWith != nil && c.town.Entities[me].Running; n++ {
			if r := walkTurnOf(t, c, me, n, ActionMove, ActionArgs{Direction: dir}); r.Status != "accepted" {
				dir = opposite(dir)
				continue
			}
			steps++
			if inReach(c.town.Entities[me].Placement.Cell, c.town.Entities[other].Placement.Cell) {
				beside++
			}
		}
		if steps < 4 || beside < steps*3/4 {
			t.Fatal("steps", steps, "beside", beside)
		}
	}
	if !yes {
		t.Fatal("nobody would run")
	}
}

// Breaking into a run on a walk takes nobody along who'd sooner walk.
func TestNobodyIsMadeToRun(t *testing.T) {
	c, me, other := walkers(t)
	together(t, c, me, "", other)
	withTraits(c.town, other, func(e *SpatialEntity) { e.Fatigue = fatigueLimit - 1; e.Hungry = true })
	if !c.town.hungerOn() {
		t.Skip("no hunger here")
	}
	walkTurnOf(t, c, me, 0, ActionRun, ActionArgs{})
	r := walkTurnOf(t, c, me, 1, ActionMove, ActionArgs{Direction: East})
	if c.town.Entities[other].WalkWith != nil {
		t.Fatal("dragged along: ", r.Message)
	}
	if !c.town.Entities[me].Running {
		t.Fatal("had to stop too")
	}
}

// A townsperson asks for a run, the player says yes, and they lead.
func TestATownspersonAsksForARun(t *testing.T) {
	c, me, other := walkers(t)
	b := c.town
	withTraits(b, other, func(e *SpatialEntity) { e.BusyWith, e.BusyUntil = ActionRest, b.now-5 })
	ask := b.walkTalk(other, me, b.walkAskChoice(other, me, true))
	b.applyWalk(Event{ActorID: other, Tick: b.now, Payload: ask.payload})
	if b.runs(me) || !b.askedToWalk(me, other) {
		t.Fatal("silence counted as a yes")
	}
	r := walkTurnOf(t, c, me, 0, ActionWalkWith, ActionArgs{Target: other})
	if r.Status != "accepted" || !c.town.runs(other) || !c.town.runs(me) || strings.Contains(r.Message, "{") {
		t.Fatal(r.Message)
	}
	from := c.town.Entities[other].Placement.Cell
	walkTurnOf(t, c, me, 1, ActionWalkWith, ActionArgs{Target: other})
	if at := c.town.Entities[other].Placement.Cell; at.FloorID == from.FloorID && manhattanDistance(from, at) < 2 {
		t.Fatal("led at a walk", from, at)
	}
}

// Some townsfolk like to run and some don't.
func TestSomeAreKeenRunners(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	keen := 0
	people := b.sortedActors()
	for _, id := range people {
		if b.keenRunner(id) {
			keen++
		}
	}
	if keen == 0 || keen == len(people) {
		t.Fatal(keen, "of", len(people))
	}
}
