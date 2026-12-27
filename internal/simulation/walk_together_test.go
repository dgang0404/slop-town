// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// walkers is a village at midday, with the player and a free townsperson who
// know each other side by side on the street.
func walkers(t *testing.T) (c *Coordinator, me, other string) {
	t.Helper()
	c = villageAt(t, Easy, 42)
	b := c.town
	c.clock.tick = tickAt(1, 12*60)
	b.now = c.clock.tick
	me = b.playerID()
	street := b.homeOf(me).Outside
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); id != me && !b.isChild(id) && !b.worksShifts(id) && !b.isStaffMember(id) {
			other = id
			break
		}
	}
	if other == "" {
		t.Fatal("nobody free")
	}
	for id, with := range map[string]string{me: other, other: me} {
		moveTo(b, id, Placement{Cell: street})
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.Seated, e.Fatigue = false, 0, false, 0
			e.Affection, e.AffectionFade, e.Trust, e.TrustFade = nil, nil, nil, nil
		})
		for range 2 * maxAffection { // Good friends, as the game makes them.
			b.warmTo(id, with)
			b.trustMore(id, with)
		}
	}
	if !b.walkFree(other) {
		t.Fatal("not free to walk")
	}
	return c, me, other
}

func walkTurnOf(t *testing.T, c *Coordinator, who string, n int, action ActionKind, args ActionArgs) Result {
	t.Helper()
	r := c.Submit(who, spatialProposal(c, fmt.Sprint("walk-", c.clock.tick, "-", n), action, args))
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	return r
}

// beginWalking starts them off with the player leading.
func beginWalking(t *testing.T, c *Coordinator, me, other string) {
	t.Helper()
	for c.town.walkAnswer(other, me, false) != "yes" { // Their answer holds for an hour or more.
		if c.clock.tick += 60; c.clock.tick > tickAt(1, 18*60) {
			t.Fatal("a close friend never says yes")
		}
		c.town.now = c.clock.tick
	}
	r := walkTurnOf(t, c, me, 0, ActionWalkWith, ActionArgs{Target: other})
	w := c.town.Entities[other].WalkWith
	if r.Status != "accepted" || w == nil || w.Other != me || w.Leads {
		t.Fatal("not walking together: ", r.Message)
	}
}

func TestWalkingTogetherKeepsBesideAndTalks(t *testing.T) {
	c, me, other := walkers(t)
	beginWalking(t, c, me, other)
	remarks, beside, steps := 0, 0, 0
	back := false
	for i := 1; i <= 24 && c.town.Entities[me].WalkWith != nil; i++ {
		dir := East
		if back {
			dir = West
		}
		r := walkTurnOf(t, c, me, i, ActionMove, ActionArgs{Direction: dir})
		if r.Status != "accepted" {
			back = !back
			continue
		}
		steps++
		if c.town.Entities[me].WalkWith == nil {
			break
		}
		if inReach(c.town.Entities[me].Placement.Cell, c.town.Entities[other].Placement.Cell) {
			beside++
		}
		if strings.Contains(r.Message, "“") {
			remarks++
		}
	}
	if steps < 10 || beside < steps*3/4 || remarks == 0 {
		t.Fatal("steps", steps, "beside", beside, "remarks", remarks)
	}
}

func TestAWalkSavedHalfwayGoesOn(t *testing.T) {
	c, me, other := walkers(t)
	beginWalking(t, c, me, other)
	if !restores(t, c.town, c) {
		t.Fatal("a walk isn't kept")
	}
	data, err := c.town.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	again, err := RestoreTown(data, c.town.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	if w := again.Entities[other].WalkWith; w == nil || w.Other != me {
		t.Fatal("lost the walk")
	}
}

func TestPartingEndsAWalkForBoth(t *testing.T) {
	c, me, other := walkers(t)
	beginWalking(t, c, me, other)
	if r := walkTurnOf(t, c, me, 1, ActionWalkWith, ActionArgs{Body: "part"}); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	if c.town.Entities[me].WalkWith != nil || c.town.Entities[other].WalkWith != nil {
		t.Fatal("still walking")
	}
	if r := walkTurnOf(t, c, me, 2, ActionWalkWith, ActionArgs{Body: "part"}); r.Status == "accepted" {
		t.Fatal("parted from nobody")
	}
}

// A townsperson asks, the player answers, and then they lead.
func TestATownspersonAsksAndLeads(t *testing.T) {
	for _, answer := range []string{"yes", "no"} {
		c, me, other := walkers(t)
		b := c.town
		withTraits(b, other, func(e *SpatialEntity) { e.BusyWith, e.BusyUntil = ActionRest, b.now-5 }) // Long done.
		ask := b.walkTalk(other, me, b.walkAskChoice(other, me, false))
		b.applyWalk(Event{ActorID: other, Tick: b.now, Payload: ask.payload})
		if b.Entities[me].WalkWith != nil || !b.askedToWalk(me, other) {
			t.Fatal("silence counted as a yes")
		}
		choices, err := c.DialogueChoices(me, other)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(choices, func(d DialogueChoice) bool { return d.Line.Topic == walkTopic+answer })
		if i < 0 {
			t.Fatal("no way to say", answer)
		}
		if r := walkTurnOf(t, c, me, 0, ActionSpeak, ActionArgs{Target: other, Speech: choices[i].Line}); r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		w := c.town.Entities[me].WalkWith
		if answer == "no" {
			if w != nil || c.town.askedToWalk(me, other) {
				t.Fatal("a no was ignored")
			}
			continue
		}
		if w == nil || w.Leads || w.Place == "" {
			t.Fatal("they don't lead", w)
		}
		from, farthest := c.town.Entities[me].Placement.Cell, 0
		for n := 1; n < 150 && c.town.Entities[me].WalkWith != nil; n++ {
			r := walkTurnOf(t, c, me, n, ActionWalkWith, ActionArgs{Target: other})
			if r.Status != "accepted" {
				t.Fatal(r.Message)
			}
			at := c.town.Entities[me].Placement.Cell
			if at.FloorID != from.FloorID {
				farthest = max(farthest, 1)
			} else {
				farthest = max(farthest, manhattanDistance(from, at))
			}
			if c.town.Entities[me].WalkWith == nil && r.ContinueWalk {
				t.Fatal("walking on with nobody")
			}
		}
		if c.town.Entities[me].WalkWith != nil || farthest == 0 {
			t.Fatal("never got anywhere", farthest)
		}
	}
}

// Nobody is made to go: not someone at odds with the asker, not a child who
// isn't family, and not someone with work to do.
func TestWalkingTakesAYes(t *testing.T) {
	c, me, other := walkers(t)
	b := c.town
	for _, p := range [][2]string{{me, other}, {other, me}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.AtOdds = true })
	}
	if got := b.walkAnswer(other, me, false); got != "no" {
		t.Fatal("went with someone they're at odds with:", got)
	}
	r := walkTurnOf(t, c, me, 0, ActionWalkWith, ActionArgs{Target: other})
	if r.Status != "accepted" || c.town.Entities[other].WalkWith != nil {
		t.Fatal(r.Status, r.Message)
	}

	c, me, other = walkers(t)
	b = c.town
	withTraits(b, other, func(e *SpatialEntity) { e.Parents = []string{"someone"} })
	if b.mayAskToWalk(me, other) {
		t.Fatal("asked a child who isn't family")
	}

	c, me, other = walkers(t)
	b = c.town
	withTraits(b, other, func(e *SpatialEntity) { e.BusyWith, e.BusyUntil = ActionStudy, b.now+30 })
	if got := b.walkAnswer(other, me, false); got != "busy" {
		t.Fatal("busy, but said", got)
	}
}

// Over a few days townsfolk ask each other, some say no, and every walk ends.
// Walks are few, and talk on them fewer, so it looks in up to eight villages.
func TestTownsfolkWalkTogether(t *testing.T) {
	yes, no, ended, talks, longest := 0, 0, 0, 0, int64(0)
	// A village has a walk or two in three days, and not every pair talks on
	// the way, so it can take a few villages to see it all.
	for seed := int64(41); seed <= 56 && (yes == 0 || no == 0 || ended == 0 || talks == 0); seed++ {
		c := villageAt(t, Easy, seed)
		me := c.town.playerID()
		for c.clock.tick < tickAt(3, 22*60) {
			told := len(c.events)
			r := c.Submit(me, spatialProposal(c, fmt.Sprint("wait-", c.clock.tick), ActionWait, ActionArgs{}))
			if r.Status != "accepted" {
				t.Fatal(r.Message)
			}
			for _, e := range c.events[told:] {
				x := e.Payload.Dialogue
				switch {
				case e.Kind == "walk_ended":
					ended++
				case e.Kind == "actors_conversed" && x.Statement.Topic == walkTopic+"ask" && x.Delivery == "yes":
					yes++
				case e.Kind == "actors_conversed" && x.Statement.Topic == walkTopic+"ask":
					no++
				case e.Kind == "actors_conversed" && c.town.Entities[e.ActorID].WalkWith != nil && c.town.Entities[e.ActorID].WalkWith.Other == e.Payload.Target:
					talks++
				}
			}
			for _, e := range c.town.Entities {
				if w := e.WalkWith; w != nil {
					longest = max(longest, c.clock.tick-w.Since)
				}
			}
		}
		if err := c.town.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	t.Log("yes", yes, "no", no, "ended", ended, "talks", talks, "longest", longest)
	if yes == 0 || no == 0 || ended == 0 || talks == 0 || longest > 75 {
		t.Fatal("yes", yes, "no", no, "ended", ended, "talks", talks, "longest", longest)
	}
}

// A question from a townsperson stops what the player is doing and opens the
// answers, with the yes first.
func TestBeingAskedToWalkReachesThePlayer(t *testing.T) {
	first, _, asker := walkers(t)
	for tick := tickAt(1, 11*60); tick < tickAt(1, 17*60); tick++ {
		if !first.town.chance("walk/try/"+asker, uint64(tick), 1000, int64(first.town.smallTalkChance(asker)/4)) {
			continue // Not this minute, whatever else is going on.
		}
		c, me, other := walkers(t)
		b := c.town
		c.clock.tick = tick - 1
		b.now = tick
		for i := range b.Businesses { // Both in a shop, staying a while.
			bz := &b.Businesses[i]
			if !b.placeOpen(bz.FloorID, tick) || worksAt(bz, me) || worksAt(bz, other) {
				continue
			}
			for _, id := range []string{me, other} {
				moveTo(b, id, Placement{Cell: bz.Entry})
			}
			withTraits(b, other, func(e *SpatialEntity) {
				e.Outing, e.OutingDay, e.VisitedDay, e.VisitUntil, e.Seated = bz.FloorID, 1, 1, tick+300, true
			})
			break
		}
		r := walkTurnOf(t, c, me, 0, ActionWait, ActionArgs{})
		if c.town.Entities[me].WalkAsked == nil {
			continue // They had something else to do first.
		}
		if r.TalkWith != other || r.TalkAbout.Topic != walkTopic+"yes" || !strings.Contains(r.Message, "“") {
			t.Fatal("not told: ", r.TalkWith, r.TalkAbout, r.Message)
		}
		choices, err := c.DialogueChoices(me, other)
		if err != nil || !slices.ContainsFunc(choices, func(d DialogueChoice) bool { return d.Line == r.TalkAbout }) {
			t.Fatal("no yes to give", err)
		}
		return
	}
	t.Fatal("nobody ever asked the player")
}
