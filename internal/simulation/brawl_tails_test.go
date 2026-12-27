// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// tailTown is a town with the player and someone else out on the street.
func tailTown(t *testing.T) (*Coordinator, func(ActionKind, ActionArgs) Result, string) {
	c, submit, other := brawlTown(t)
	b := c.town
	b.Gangs = nil
	at := b.businessOn(b.gangTurfs()[0]).Outside
	for _, id := range []string{b.playerID(), other} {
		moveTo(b, id, Placement{Cell: at})
	}
	withTraits(b, other, func(e *SpatialEntity) { e.TripKind = "" })
	return c, submit, other
}

func TestBeingFollowed(t *testing.T) {
	t.Parallel()
	c, submit, other := tailTown(t)
	b := c.town
	player := b.playerID()
	tick := c.clock.Tick()
	follow := func(b *Town, tick int64) {
		withTraits(b, other, func(e *SpatialEntity) {
			e.Tailing = &Tail{Whom: player, Since: tick, Until: tick + 60, SeenAt: tick, Why: tailDislike}
		})
	}
	b.now = tick
	if b.tailCause(other, player) != "" {
		t.Fatal("a reason to follow a stranger")
	}
	withTraits(b, other, func(e *SpatialEntity) { e.Affection = setTo(e.Affection, player, tailGrudge) })
	if b.tailCause(other, player) != tailDislike {
		t.Fatal("no reason for a grudge")
	}
	if b.canFace(player, other) {
		t.Fatal("faced someone who isn't following")
	}
	follow(b, tick)
	if err := b.validTail(other, b.Entities[other]); err != nil {
		t.Fatal(err)
	}
	noticed := int64(0)
	for n := tick + 1; n < tick+60 && noticed == 0; n++ {
		b.now = n
		b.watchTails(n)
		if b.Entities[other].Tailing == nil {
			t.Fatal("gave up in plain sight")
		}
		if b.Entities[other].Tailing.Spotted == n {
			noticed = n
		}
	}
	if noticed == 0 || !strings.Contains(b.tailTold(player, noticed), "following you") || b.tailTold(player, noticed+1) != "" {
		t.Fatal("never noticed, or not told once", noticed)
	}
	b.now = tick
	if !b.canFace(player, other) {
		t.Fatal("can't face them")
	}
	r := submit(ActionFaceOne, ActionArgs{Target: other})
	if r.Status != "accepted" || strings.ContainsAny(r.Message, "{}") || c.town.Entities[other].Tailing != nil {
		t.Fatal("faced, and still at it", r)
	}
	// Out of sight long enough, they give up.
	b = c.town
	follow(b, c.clock.Tick())
	withTraits(b, other, func(e *SpatialEntity) { e.Tailing.Spotted = c.clock.Tick() })
	moveTo(b, other, Placement{Cell: b.homeOf(other).Entry})
	from := c.clock.Tick()
	for n := from; n < from+20 && b.Entities[other].Tailing != nil; n++ {
		b.now = n
		b.watchTails(n)
	}
	b.now = from
	if b.Entities[other].Tailing != nil || b.Entities[player].TailTold.Kind != tailGone {
		t.Fatal("not shaken off")
	}
	// A shout sends them off.
	moveTo(b, other, b.Entities[player].Placement)
	follow(b, from)
	b.noteTails(Event{Kind: "alarm_raised", ActorID: player, Tick: from, Payload: EventPayload{Destination: b.Entities[player].Placement.Cell}})
	if b.Entities[other].Tailing != nil {
		t.Fatal("not frightened off")
	}
	// Something said brings them close enough to hear.
	follow(b, from)
	b.noteTails(Event{Kind: "actors_conversed", ActorID: player, Tick: from, Payload: EventPayload{Target: b.TownsfolkID(3)}})
	if b.Entities[other].Tailing.Near <= from {
		t.Fatal("didn't come closer to listen")
	}
}

func TestFollowingSomeone(t *testing.T) {
	t.Parallel()
	c, submit, other := tailTown(t)
	player := c.town.playerID()
	options, err := c.AvailableActions(player)
	if err != nil || !slices.ContainsFunc(options, func(o ActionOption) bool { return o.Action == ActionTail }) {
		t.Error("not offered", err)
	}
	r := submit(ActionTail, ActionArgs{Target: other})
	if r.Status != "accepted" || c.town.Entities[player].Tailing == nil {
		t.Fatal(r)
	}
	said := r.Message
	for range 60 {
		if c.town.Entities[player].Tailing == nil {
			break
		}
		r = submit(ActionTail, ActionArgs{Target: other})
		if r.Status != "accepted" {
			t.Fatal("couldn't go on", r)
		}
		said += "\n" + r.Message
		if err := c.town.validTail(player, c.town.Entities[player]); err != nil {
			t.Fatal(err)
		}
	}
	if n := strings.Count(said, "You keep a little way behind") + strings.Count(said, "You hang back"); n == 0 || n > 3 {
		t.Error("said", n, "times:", said)
	}
	if strings.ContainsAny(said, "{}") {
		t.Error("an unfilled line in", said)
	}
	t.Log(said[max(0, len(said)-600):])
	b := c.town
	b.now = c.clock.Tick()
	for n := 1; n <= b.townsfolkCount(); n++ {
		if id := b.TownsfolkID(n); b.isChild(id) {
			if _, failure := b.planTail(player, b.Entities[player], id); failure == nil {
				t.Fatal("followed a child")
			}
		}
	}
}
