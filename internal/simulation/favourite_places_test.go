// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Favourites follow nature without being the same for everyone alike, and
// nobody's is where they work.
func TestFavouritePlacesFollowNature(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	kinds := map[bool]map[string]int{true: {}, false: {}}
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if b.isChild(id) {
			continue
		}
		for _, out := range []bool{true, false} {
			withTraits(b, id, func(e *SpatialEntity) {
				e.Outgoing = introvertedLevel
				if out {
					e.Outgoing = outgoingLevel
				}
			})
			bz := b.businessOn(b.favouritePlace(id))
			if bz == nil || worksAt(bz, id) {
				t.Fatal("no favourite, or their work", id)
			}
			kinds[out][bz.Kind]++
		}
	}
	count := func(out bool, of []string) (n int) {
		for kind, k := range kinds[out] {
			if slices.Contains(of, kind) {
				n += k
			}
		}
		return n
	}
	t.Log("outgoing", kinds[true], "introverted", kinds[false])
	if count(true, tableKinds) <= count(false, tableKinds) || count(false, quietKinds) <= count(true, quietKinds) {
		t.Error("nature makes no difference")
	}
	if len(kinds[true]) < 4 || len(kinds[false]) < 4 {
		t.Error("everyone alike likes the same")
	}
}

// Where someone likes to go is asked, told to a friend, and remembered.
func TestAskingWhereTheyLikeToGo(t *testing.T) {
	t.Parallel()
	b := fullFeelingsTown(t, 42).town
	me, other := b.playerID(), workerID(t, b, 0)
	b.now = tickAt(1, 600)
	withTraits(b, me, func(e *SpatialEntity) { e.Affection = setTo(e.Affection, other, 6) })
	withTraits(b, other, func(e *SpatialEntity) { e.Affection = setTo(e.Affection, me, 6) })
	place := b.placeName(b.favouritePlace(other))
	asked := false
	for _, c := range b.bornAsks(me, other) {
		if c.Line.Topic != bornAskTopic+bornToldFond {
			continue
		}
		asked = true
		x := b.personalExchange(me, other, c).payload.Dialogue
		t.Log(x.Words, x.Reply)
		if !strings.Contains(strings.ToLower(x.Reply), strings.ToLower(place)) {
			t.Error("not told", place, x.Reply)
		}
		b.noteBorn(Event{Kind: "actors_conversed", ActorID: me, Tick: b.now, Payload: EventPayload{Target: other, Dialogue: x}})
	}
	if !asked || !strings.Contains(b.favouriteKnown(me, other), place) || slices.ContainsFunc(b.bornAsks(me, other), func(c DialogueChoice) bool { return c.Line.Topic == bornAskTopic+bornToldFond }) {
		t.Error("asked", asked, "known", b.favouriteKnown(me, other))
	}
}

// Somebody spends an evening at their favourite place, walking there
// themselves, and leaves it again.
func TestAnEveningAtAFavouritePlace(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	day := int64(2)
	b.now = tickAt(day, 17*60+30)
	c.clock.tick = b.now
	id, place := "", ""
	for n := 1; n <= b.townsfolkCount() && id == ""; n++ {
		who := b.TownsfolkID(n)
		bz := b.businessOn(b.favouritePlace(who))
		if bz == nil || !b.hasTable(bz.FloorID) || b.kindOf(bz).Closes < 20 || b.offWork(bz.Worker, day) || b.workplaceOf(who) != nil || b.isOfficer(who) {
			continue
		}
		id, place = who, bz.FloorID
		withTraits(b, bz.Worker, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.Placement = false, 0, Placement{Cell: bz.Entry}
			e.WokeAt, e.AteBy, e.Hungry, e.Fatigue = b.now-6*60, b.now, false, 0
		})
	}
	if id == "" {
		t.Fatal("nobody likes anywhere open late")
	}
	withTraits(b, id, func(e *SpatialEntity) {
		e.Asleep, e.WakeAt = false, 0
		e.WokeAt, e.AteBy, e.Hungry, e.Fatigue = b.now-6*60, b.now, false, 0
		e.StrollUntil, e.EveningAt = b.now+90, place
		e.Outing, e.OutingDay, e.VisitedDay = "", 0, day
		e.TripDay = day
	})
	sat, left := false, false
	for n := range 130 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", n), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(n, r)
		}
		e := c.town.Entities[id]
		sat = sat || e.Placement.Cell.FloorID == place && e.Seated
		if left = sat && e.Placement.Cell.FloorID != place; left {
			break
		}
	}
	if e := c.town.Entities[id]; !sat || !left {
		t.Error("sat", sat, "left", left, "at", e.Placement.Cell, "for", place, "busy", e.BusyWith)
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
}
