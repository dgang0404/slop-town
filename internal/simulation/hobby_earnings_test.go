// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A performance is paid for by those who saw it and the house, every coin
// from somewhere, and a better one more often. The player tips by choice.
func TestAPerformanceIsPaidFor(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	b.now = tickAt(3, 16*60)
	var pub *Business
	for i := range b.Businesses {
		if z := &b.Businesses[i]; pub == nil && !z.Shut && (z.Kind == "pub" || z.Kind == "cafe" || z.Kind == "tea-room") {
			pub = z
		}
	}
	if pub == nil {
		t.Fatal("nowhere to play")
	}
	pub.Money += b.coins(50)
	me, lead := b.playerID(), ""
	var saw []string
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		if b.isChild(id) || worksAt(pub, id) {
			continue
		}
		withTraits(b, id, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.Money = false, 0, b.coins(500) })
		if lead == "" {
			lead = id
		} else if len(saw) < 30 {
			saw = append(saw, id)
		}
	}
	for _, id := range append([]string{lead, me}, saw...) {
		moveTo(b, id, Placement{Cell: pub.Entry})
	}
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.Money = false, 0, b.coins(20) })
	earned := map[int]int64{}
	for _, skill := range []int{showSkill, 10} {
		for n := range int64(8) {
			specialist(b, lead, "music", skill)
			total, had, mine := b.moneyTotal(), b.Entities[lead].Money, b.Entities[me].Money
			b.paidForShow(Event{Kind: "hobby_shown", ActorID: lead, Tick: b.now + n, Payload: EventPayload{Body: "music"}}, append([]string{me}, saw...))
			if got := b.moneyTotal(); got != total {
				t.Fatal("money", total, got)
			}
			if b.Entities[me].Money != mine {
				t.Fatal("the player tipped without choosing to")
			}
			earned[skill] += b.Entities[lead].Money - had
		}
	}
	t.Log("earned", earned)
	if earned[showSkill] <= 0 || earned[10] <= earned[showSkill] {
		t.Error("a better one isn't paid better", earned)
	}
	b.Shown.Tick = b.now
	total := b.moneyTotal()
	effect, failure := b.planTip(me, b.Entities[me], lead, "2")
	if failure != nil {
		t.Fatal(failure)
	}
	b.tipped(Event{Kind: effect.kind, ActorID: me, Tick: b.now, Payload: effect.payload})
	if b.Entities[me].Money != b.coins(18) || b.moneyTotal() != total {
		t.Error("tip", b.Entities[me].Money, total, b.moneyTotal())
	}
	if _, failure := b.planTip(me, b.Entities[me], lead, ""); failure == nil {
		t.Error("tipped twice")
	}
	if err := b.validShown(); err != nil {
		t.Error(err)
	}
}
