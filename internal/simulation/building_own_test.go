// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Now and then somebody makes up their mind to build, one at a time and only
// while there are plots to spare.
func TestWhoMakesUpTheirMindToBuild(t *testing.T) {
	t.Parallel()
	_, b, _ := buildingTown(t, 42)
	first := int64(0)
	for day := int64(2); day < 90 && first == 0; day++ {
		b.now = tickAt(day, 0)
		if b.ownRounds(day); b.Council.Wants != "" {
			first = day
		}
	}
	who := b.Council.Wants
	if who == "" {
		t.Fatal("nobody wanted to build in three months")
	}
	t.Log("day", first, who, "household of", len(b.homeOf(who).household()), "of", len(b.freePlots()), "plots")
	if who == player || b.isChild(who) || !b.couldBuild(who, first) {
		t.Fatal("the wrong builder")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	// While theirs is on the go, nobody else begins.
	c := b.Council.clone()
	c.Wants = ""
	c.Builds = []Build{{Asker: who, Door: b.freePlots()[0].door, Plan: b.designs()[0], Asked: first, Given: first}}
	b.Council = c
	for day := first + 1; day < first+90; day++ {
		if b.ownRounds(day); b.Council.Wants != "" {
			t.Fatal("two at once", day)
		}
	}
	// Told no, they leave it a week or more.
	b.Council = b.Council.clone()
	b.Council.Builds[0].Given, b.Council.Builds[0].Refused = 0, first
	if b.couldBuild(who, first+1) || !b.couldBuild(who, first+30) {
		t.Fatal("asks again the next day, or never")
	}
}

// ownBuilder is a townsperson who could build and has the third day off.
func ownBuilder(t *testing.T, b *Town) string {
	t.Helper()
	for _, id := range b.grownTownsfolk() {
		if h := b.homeOf(id); b.couldBuild(id, 3) && len(h.household()) == 1 && (!b.worksShifts(id) || b.offWork(id, 3)) && !b.onCouncil(id) {
			return id
		}
	}
	t.Fatal("nobody to build")
	return ""
}

// They walk to the hall and ask, by the player's own rules.
func TestATownspersonAsksForAPlot(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	id := ownBuilder(t, b)
	cl := b.Council.clone()
	cl.Wants = id
	b.Council = cl
	b.now = tickAt(3, b.minutesOf(id, ownAskHour))
	c.clock.tick = b.now
	withTraits(b, id, func(e *SpatialEntity) {
		e.Asleep, e.WakeAt, e.Placement = false, 0, Placement{Cell: b.homeOf(id).Outside}
	})
	for i := 0; i < 90 && c.town.buildOf(id) == nil; i++ {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	x := c.town.buildOf(id)
	if x == nil || c.town.Council.Wants != "" {
		t.Fatal("never asked", c.town.Entities[id].Placement, c.town.ClockMinute(c.clock.Tick())/60)
	}
	t.Log(id, "asked at", c.town.ClockMinute(c.clock.Tick()), *x)
	if m, ok := c.town.plotMatter(); !ok || m.Subject != id {
		t.Fatal("not on the next meeting's list")
	}
	if !restores(t, c.town, c) {
		t.Fatal("the save lost it")
	}
}

// Given a plot, they put up the last of it, move in and fit it out.
func TestATownspersonBuildsAHouse(t *testing.T) {
	t.Parallel()
	c, b, _ := buildingTown(t, 42)
	id := ownBuilder(t, b)
	at := b.freePlots()[0]
	plan := BuildPlan{Walls: b.wallsHere()[0], Rooms: 1}
	cl := b.Council.clone()
	cl.Builds = []Build{{Asker: id, Door: at.door, Plan: plan, Asked: 1, Given: 1, Goes: plan.goes() - 1, Loads: 6, Last: 3, Day: 3}}
	b.Council = cl
	was := b.homeOf(id).FloorID
	b.now = tickAt(3, 10*60+5)
	c.clock.tick = b.now
	withTraits(b, id, func(e *SpatialEntity) {
		e.Asleep, e.WakeAt, e.Placement, e.Coordination, e.Strength = false, 0, Placement{Cell: b.outsideOf(at)}, maxStat, maxStat
	})

	// It's their building day, and all hands are welcome: the player's too.
	withTraits(b, player, func(e *SpatialEntity) { e.Placement = Placement{Cell: b.outsideOf(at)} })
	if x := b.siteAt(player); x == nil || x.Asker != id || !slices.Contains(b.buildingWork(player), "") && len(b.buildingWork(player)) == 0 {
		t.Fatal("the player can't lend a hand", b.buildingWork(player))
	}
	b.now = tickAt(2, 12*60)
	if look := b.siteLook(b.outsideOf(at), player); !strings.Contains(look, "all hands welcome") {
		t.Fatal("no note on the post:", look)
	}
	b.now = c.clock.tick

	moved := false
	for i := 0; i < 420; i++ { // Till five o'clock.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
		moved = moved || c.town.homeOf(id).FloorID != was
		if x := c.town.buildOf(id); moved && len(x.Fitted) > 0 {
			break
		}
	}
	x := c.town.buildOf(id)
	t.Log(c.town.ClockMinute(c.clock.Tick())/60, "o'clock", *x, c.town.homeOf(id).FloorID)
	if !x.finished() || !moved || len(x.Fitted) == 0 {
		t.Fatal("the house isn't theirs, or has nothing in it")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("the save lost it")
	}
}
