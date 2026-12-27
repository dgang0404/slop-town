// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Every big town has the three places, each kept by someone good at it, and
// the player can start there: the money goes in the till, and the hobby's theirs.
func TestTeachersForALiving(t *testing.T) {
	t.Parallel()
	c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	places := map[string]*Business{}
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; len(taughtAt(bz.Kind)) > 0 {
			if places[bz.Kind] != nil || b.isWorkplace(bz) {
				t.Fatal("two of them, or the player's workplace:", bz.Kind)
			}
			places[bz.Kind] = bz
			for _, key := range taughtAt(bz.Kind) {
				if b.skillOf(bz.Worker, key) < showSkill {
					t.Error(bz.Kind, "taught by someone who can't", key)
				}
			}
		}
	}
	if len(places) != len(teachingKinds) {
		t.Fatal("places", len(places))
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	me, room := b.playerID(), places[musicRoomKind]
	for day := int64(2); ; day++ {
		if day > 12 {
			t.Fatal("never open")
		}
		if b.now = tickAt(day, 18*60); !b.offWork(room.Worker, day) && b.openAt(room, b.now) {
			break
		}
	}
	for _, id := range []string{me, room.Worker} {
		moveTo(b, id, Placement{Cell: room.Entry})
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.BusyWith, e.BusyUntil, e.LessonDay = false, 0, "", 0, 0 })
	}
	withTraits(b, me, func(e *SpatialEntity) { e.Money, e.Hobbies = b.coins(100), []Hobby{{Kind: "painting", Skill: 3}} })
	if b.lessonPlace("music") != room {
		t.Fatal("not teaching")
	}
	total, till := b.moneyTotal(), room.Money
	effect, failure := b.planCoaching(me, b.Entities[me], ActionLesson, room.Worker, "music")
	if failure != nil {
		t.Fatal(failure)
	}
	b.Entities[me] = effect.entity
	b.coached(Event{Kind: effect.kind, ActorID: me, Tick: b.now, Payload: effect.payload})
	if !b.hasHobby(me, "music") || b.skillOf(me, "music") != 1 || b.moneyTotal() != total || room.Money <= till {
		t.Error("a first lesson", b.Entities[me].Hobbies, total, b.moneyTotal(), till, room.Money)
	}
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
}

// Somebody out for the evening walks to a teacher's place, pays, and learns.
func TestTownsfolkGoForLessons(t *testing.T) {
	t.Parallel()
	for kind, trip := range map[string]string{musicRoomKind: "music", sportsClubKind: coachingTripKind} {
		c, err := fullTown(TownSetup{Town: TownLarge}).NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		var z *Business
		for i := range b.Businesses {
			if b.Businesses[i].Kind == kind {
				z = &b.Businesses[i]
			}
		}
		id := ""
		for n := 1; n <= b.townsfolkCount() && id == ""; n++ {
			if who := b.TownsfolkID(n); !b.isChild(who) && !b.isOfficer(who) && b.workplaceOf(who) == nil {
				id = who
			}
		}
		if id == "" || z == nil {
			t.Fatal("nobody free, or nowhere to go", id, z)
		}
		key := taughtAt(kind)[0]
		day := int64(2)
		for ; ; day++ {
			if day > 60 {
				t.Fatal("never wants a lesson")
			}
			b.now = tickAt(day, 18*60)
			withTraits(b, id, func(e *SpatialEntity) { e.Money = b.coins(500); e.Hobbies = []Hobby{{Kind: "music", Skill: 2}} })
			if !b.offWork(z.Worker, day) && b.wouldPay(id, z.Worker, key) {
				break
			}
		}
		c.clock.tick = b.now
		withTraits(b, z.Worker, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.Placement = false, 0, Placement{Cell: z.Entry}
			e.WokeAt, e.AteBy, e.Hungry, e.Fatigue = b.now-6*60, b.now, false, 0
		})
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt = false, 0
			e.WokeAt, e.AteBy, e.Hungry, e.Fatigue = b.now-6*60, b.now, false, 0
			e.TripDay, e.TripKind, e.TripUntil = day, trip, 0
			e.Outing, e.OutingDay = "", 0
		})
		went := false
		for n := range 120 {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(n, r)
			}
			if went = c.town.Entities[id].LessonDay == day; went {
				break
			}
		}
		if e := c.town.Entities[id]; !went {
			t.Error(kind, "never had a lesson; on", e.TripKind, "at", e.Placement.Cell, "busy", e.BusyWith, "teacher at", c.town.Entities[z.Worker].Placement.Cell)
		}
		if err := c.town.Validate(); err != nil {
			t.Fatal(kind, err)
		}
	}
}
