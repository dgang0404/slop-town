// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// walkingFriends is walkers with more free townsfolk beside them, all good
// friends with one another, on an evening when nobody's at work.
func walkingFriends(t *testing.T, n int) (c *Coordinator, me string, friends []string) {
	t.Helper()
	c, me, first := walkers(t)
	b := c.town
	c.clock.tick = tickAt(1, 18*60)
	b.now = c.clock.tick
	friends = []string{first}
	for i := 1; i <= b.townsfolkCount() && len(friends) < n; i++ {
		id := b.TownsfolkID(i)
		if id == me || id == first || b.isChild(id) {
			continue
		}
		moveTo(b, id, Placement{Cell: b.Entities[me].Placement.Cell})
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.Seated, e.Fatigue = false, 0, false, 0
			e.Affection, e.AffectionFade, e.Trust, e.TrustFade = nil, nil, nil, nil
		})
		if b.walkFree(id) {
			friends = append(friends, id)
		}
	}
	if len(friends) < n {
		t.Fatal("too few free townsfolk: ", len(friends))
	}
	everyone := append([]string{me}, friends...)
	for _, id := range everyone {
		for _, with := range everyone {
			if id == with {
				continue
			}
			for range 2 * maxAffection {
				b.warmTo(id, with)
				b.trustMore(id, with)
			}
		}
	}
	return c, me, friends
}

// together sets a leader off with companions, as their yeses would.
func together(t *testing.T, c *Coordinator, leader, place string, companions ...string) {
	t.Helper()
	for _, id := range companions {
		c.town.startWalk(leader, id, place, false, c.clock.tick)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestAGroupWalksTogether(t *testing.T) {
	c, me, friends := walkingFriends(t, 3)
	for n, id := range friends { // Each is asked, and answers for themselves.
		for c.town.walkAnswer(id, me, false) != "yes" {
			if c.clock.tick += 30; c.clock.tick > tickAt(1, 21*60) {
				t.Fatal("a good friend never says yes to a group")
			}
			c.town.now = c.clock.tick
		}
		if !inReach(c.town.Entities[me].Placement.Cell, c.town.Entities[id].Placement.Cell) {
			moveTo(c.town, id, Placement{Cell: c.town.Entities[me].Placement.Cell})
		}
		r := walkTurnOf(t, c, me, n, ActionWalkWith, ActionArgs{Target: id})
		if r.Status != "accepted" || c.town.walkLeader(id) != me {
			t.Fatal("didn't come: ", r.Message)
		}
	}
	beside, steps, back := 0, 0, false
	for i := 10; i < 34; i++ {
		dir := East
		if back {
			dir = West
		}
		if r := walkTurnOf(t, c, me, i, ActionMove, ActionArgs{Direction: dir}); r.Status != "accepted" {
			back = !back
			continue
		}
		for _, id := range c.town.companions(me) {
			steps++
			if inReach(c.town.Entities[me].Placement.Cell, c.town.Entities[id].Placement.Cell) {
				beside++
			}
		}
	}
	if steps < 30 || beside < steps*3/4 {
		t.Fatal("steps", steps, "beside", beside)
	}
}

// Someone leaving doesn't end it for the rest, and a save made then goes on.
func TestOneLeavesAndTheRestGoOn(t *testing.T) {
	c, me, f := walkingFriends(t, 3)
	together(t, c, me, "", f...)
	c.town.endWalk(f[0], me, c.clock.tick, true)
	if c.town.Entities[f[0]].WalkWith != nil || !slices.Equal(c.town.companions(me), f[1:]) {
		t.Fatal("left with", c.town.companions(me))
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("a group isn't kept")
	}
	if r := walkTurnOf(t, c, me, 1, ActionWalkWith, ActionArgs{Body: "part"}); r.Status != "accepted" {
		t.Fatal(r.Message)
	}
	for _, id := range append([]string{me}, f...) {
		if c.town.Entities[id].WalkWith != nil {
			t.Fatal(id, "is still walking")
		}
	}
}

// When whoever leads goes, the walk is over for everyone.
func TestTheLeaderGoingEndsIt(t *testing.T) {
	c, me, f := walkingFriends(t, 3)
	b := c.town
	together(t, c, f[0], b.Businesses[0].FloorID, me, f[1], f[2])
	withTraits(b, f[0], func(e *SpatialEntity) { e.Fatigue = fatigueLimit })
	walkTurnOf(t, c, me, 1, ActionWait, ActionArgs{})
	for _, id := range append([]string{me}, f...) {
		if c.town.Entities[id].WalkWith != nil {
			t.Fatal(id, "is still walking")
		}
	}
}

// Nobody has to walk with someone they're at odds with, whoever asks, and a
// leader has only so much room.
func TestAGroupTakesEveryonesYes(t *testing.T) {
	c, me, f := walkingFriends(t, 3)
	b := c.town
	together(t, c, me, "", f[0])
	for _, p := range [][2]string{{f[0], f[1]}, {f[1], f[0]}} {
		b.changeBond(p[0], p[1], func(r *Bond) { r.AtOdds = true })
	}
	if got := b.walkAnswer(f[1], me, false); got != "no" {
		t.Fatal("came along beside someone they're at odds with:", got)
	}
	if got := b.joinAnswer(me, f[1]); got != "no" {
		t.Fatal("let in someone a companion is at odds with:", got)
	}

	c, me, f = walkingFriends(t, 5)
	together(t, c, me, "", f[:4]...)
	if c.town.mayAskToWalk(me, f[4]) || c.town.mayAskToJoin(f[4], me) {
		t.Fatal("no end to the room")
	}
	if r := walkTurnOf(t, c, me, 1, ActionWalkWith, ActionArgs{Target: f[4]}); r.Status == "accepted" || !strings.Contains(r.Message, "enough of you") {
		t.Fatal(r.Status, r.Message)
	}
}

// The player asks to join two townsfolk, and a townsperson asks to join the
// player.
func TestAskingToJoinAWalk(t *testing.T) {
	joined, refused := false, false
	for half := int64(0); half < 6 && (!joined || !refused); half++ {
		c, me, f := walkingFriends(t, 2)
		b := c.town
		c.clock.tick += half * 30
		b.now = c.clock.tick
		if !b.walkFree(f[0]) || !b.walkFree(f[1]) {
			continue
		}
		together(t, c, f[0], b.Businesses[0].FloorID, f[1])
		want := b.joinAnswer(f[1], me)
		r := walkTurnOf(t, c, me, 0, ActionWalkWith, ActionArgs{Target: f[1]})
		if r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		if in := c.town.walkLeader(me) == f[0]; in != (want == "yes") {
			t.Fatal("answered ", want, " but ", r.Message)
		}
		joined, refused = joined || want == "yes", refused || want != "yes"
	}
	if !joined {
		t.Fatal("good friends never let the player join")
	}

	for _, answer := range []string{"yes", "no"} {
		c, me, f := walkingFriends(t, 2)
		b := c.town
		together(t, c, me, "", f[0])
		choices := b.walkChoices(f[1], me)
		if len(choices) != 1 || choices[0].Line.Topic != walkTopic+"join" {
			t.Fatal("no way to ask", choices)
		}
		ask := b.walkTalk(f[1], me, choices[0])
		b.applyWalk(Event{ActorID: f[1], Tick: b.now, Payload: ask.payload})
		if b.Entities[f[1]].WalkWith != nil || !b.askedToWalk(me, f[1]) {
			t.Fatal("silence counted as a yes")
		}
		mine := b.walkChoices(me, f[1])
		i := slices.IndexFunc(mine, func(d DialogueChoice) bool { return d.Line.Topic == walkTopic+answer })
		if i < 0 {
			t.Fatal("no way to say", answer)
		}
		if r := walkTurnOf(t, c, me, 0, ActionSpeak, ActionArgs{Target: f[1], Speech: mine[i].Line}); r.Status != "accepted" {
			t.Fatal(r.Message)
		}
		if in := c.town.walkLeader(f[1]) == me; in != (answer == "yes") {
			t.Fatal("said", answer, "and they're along:", in)
		}
	}
}

// A townsperson leads a group to a door, and they all get there.
func TestATownspersonLeadsAGroup(t *testing.T) {
	c, me, f := walkingFriends(t, 3)
	b := c.town
	place, inside := b.walkPlace(f[0], f[1], b.now)
	for _, id := range []string{me, f[1], f[2]} {
		b.startWalk(f[0], id, place, inside, b.now)
	}
	most := 0
	for n := 1; n < 150 && c.town.Entities[me].WalkWith != nil; n++ {
		most = max(most, len(c.town.companions(f[0])))
		if r := walkTurnOf(t, c, me, n, ActionWalkWith, ActionArgs{Target: f[0]}); r.Status != "accepted" {
			t.Fatal(r.Message)
		}
	}
	if c.town.Entities[me].WalkWith != nil || most != 3 {
		t.Fatal("never got anywhere, with at most", most)
	}
}

// Asking someone along is offered only when they could come now (owner, 26
// December 2026: Invite is there only if you can really invite them).
func TestNoWalkAskedOfSomeoneWhoCantCome(t *testing.T) {
	c, me, friends := walkingFriends(t, 1)
	b, id := c.town, friends[0]
	for !b.walkFree(id) {
		if c.clock.tick += 30; c.clock.tick > tickAt(1, 21*60) {
			t.Skip("never free today")
		}
		b.now = c.clock.tick
	}
	asks := func() bool {
		return slices.ContainsFunc(b.walkChoices(me, id), func(c DialogueChoice) bool { return asksToWalk(c.Line.Topic) })
	}
	if !asks() {
		t.Fatal("free, and not asked along")
	}
	e := b.Entities[id]
	e.Fatigue = fatigueLimit // Worn out: they couldn't come.
	b.Entities[id] = e
	if asks() {
		t.Fatal("asked along when they can't come")
	}
}
