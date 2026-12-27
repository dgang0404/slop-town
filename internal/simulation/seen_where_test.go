// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// People in a shop note who else is there; told to somebody who was there
// too it checks out, a false place is caught by whoever saw otherwise and
// believed by anyone else, and it's all forgotten in a few days.
func TestWhoWasSeenWhere(t *testing.T) {
	t.Parallel()
	c := fullFeelingsTown(t, 42)
	b := c.town
	me, friend, kai := b.playerID(), workerID(t, b, 0), workerID(t, b, 1)
	b.now = tickAt(1, 11*60) / regularEvery * regularEvery
	for _, pair := range [][2]string{{me, friend}, {me, kai}, {friend, me}, {friend, kai}, {kai, me}, {kai, friend}} {
		b.changeBond(pair[0], pair[1], func(r *Bond) {})
		withTraits(b, pair[0], func(e *SpatialEntity) {
			days, last := map[string]int{pair[1]: 9}, map[string]int64{pair[1]: 1}
			for other, n := range e.SeenDays {
				if other != pair[1] {
					days[other], last[other] = n, e.SeenLast[other]
				}
			}
			e.SeenDays, e.SeenLast = days, last
			e.Asleep, e.WakeAt = false, 0
		})
	}
	place := ""
	for i := range b.Businesses {
		bz := &b.Businesses[i]
		if !b.notShop(bz) && !worksAt(bz, friend) && !worksAt(bz, kai) && b.placeOpen(bz.FloorID, b.now) {
			place = bz.FloorID
			for _, id := range []string{me, friend, kai} {
				moveTo(b, id, Placement{Cell: bz.Entry})
			}
			break
		}
	}
	start := b.now
	for range 3 {
		b.noteWhoIsWhere(c.scope, b.now)
		b.now += regularEvery
	}
	want := SeenNote{Whom: kai, Place: place, From: start, Until: start + 2*regularEvery}
	for _, id := range []string{me, friend} {
		if n, ok := b.lastSeen(id, kai); !ok || n != want {
			t.Fatal("not noted", id, n, want)
		}
	}
	if known := b.seenKnown(me, kai); !strings.Contains(known, b.placeName(place)) {
		t.Error("not on a close look", known)
	}
	if said := b.seenAbout(friend, kai); !strings.Contains(said, b.placeName(place)) {
		t.Error("not told when asked", said)
	}
	tell := func(topic, verdict string) {
		t.Helper()
		b.changeBond(me, friend, func(r *Bond) { r.SeenTold = 0 })
		for _, choice := range b.seenTells(me, friend) {
			if choice.Line.Topic != topic+kai {
				continue
			}
			x := b.personalExchange(me, friend, choice).payload.Dialogue
			t.Log(b.actOf(choice.Line).key, x.Words, x.Reply)
			if x.Delivery != verdict || strings.ContainsAny(x.Words+x.Reply, "{}~") || x.Reply == "" {
				t.Error(x, "not", verdict)
			}
			b.noteSeenTold(Event{Kind: "actors_conversed", ActorID: me, Tick: b.now, Payload: EventPayload{Target: friend, Dialogue: x}})
			if len(b.seenTells(me, friend)) != 0 {
				t.Error("told twice in a day")
			}
			return
		}
		t.Error("can't say", topic)
	}
	trust := func() int { return b.Entities[friend].Trust[me] }
	was := trust()
	tell(seenTopic, seenSame)
	if trust() != was+1 {
		t.Error("a matching account earned nothing", was, trust())
	}
	was = trust()
	tell(falseTopic, seenOdd)
	if trust() >= was {
		t.Error("a false one cost nothing", was, trust())
	}
	withTraits(b, friend, func(e *SpatialEntity) { e.Seen, e.LiesHeard = nil, nil })
	was = trust()
	tell(falseTopic, seenNew)
	if heard := b.Entities[friend].LiesHeard; trust() != was || len(heard) != 1 || heard[0].About != kai || heard[0].Liar != me {
		t.Error("not believed", heard)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	b.now += 5 * minutesPerDay
	if _, ok := b.lastSeen(me, kai); ok {
		t.Error("never forgotten")
	}
}
