// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// A regular remarks on the player getting better at their work, once their
// skill has grown, and not again until it grows more (regulars_notice.go).
func TestRegularsNoticeGettingBetter(t *testing.T) {
	c := townWith(t, 42, TownLarge, 0, -1, nil)
	b := c.town
	me := b.playerID()
	floor := b.shiftFloor(me)
	bz := b.businessOn(floor)
	if bz == nil {
		t.Skip("the player has no shop shift on this seed")
	}
	regular := ""
	for _, id := range b.sortedActors() {
		if id != me && !b.employedAt(bz, id) && !b.isChild(id) {
			regular = id
			break
		}
	}
	setUp := func(day int64) bool {
		if b.offWork(me, day) {
			return false
		}
		_, _, start, _, _ := b.workShiftOf(me)
		at := tickAt(day, start+60)
		at -= at % regularEvery
		c.clock.tick, b.now = at, at
		for _, id := range []string{me, regular} {
			moveTo(b, id, Placement{Cell: bz.Entry})
			withTraits(b, id, func(e *SpatialEntity) {
				e.Asleep, e.WakeAt, e.WalkWith = false, 0, nil
				e.Exhausted, e.Groggy, e.RestedAt, e.WokeAt = false, false, b.now, b.now
				e.ToiletBy, e.ToiletWorse = 0, 0
				e.SeenDays = map[string]int{me: 9, regular: 9}
				if id == regular {
					e.Outgoing, e.Warm = 10, 10
				}
			})
		}
		return true
	}
	remarks := func() []Event {
		events, err := b.applyRegularsNotice(Event{}, nil, c.clock)
		if err != nil {
			t.Fatal(err)
		}
		return events
	}
	day := townDay(b.now)
	for ; !setUp(day); day++ {
	}
	kind, words, ok := b.workHere(me, bz)
	if !ok {
		t.Fatal("no task for the player")
	}
	if got := remarks(); len(got) != 0 {
		t.Fatal("a remark with no skill to notice:", got)
	}
	withTraits(b, me, func(e *SpatialEntity) {
		e.Record.Skills = map[string]Proficiency{kind: {Skill: 2}}
	})
	heard := ""
	for tries := 0; tries < 20 && heard == ""; day++ {
		if !setUp(day) {
			continue
		}
		tries++
		for _, ev := range remarks() {
			if ev.Kind == regularNoticedKind && ev.Payload.Target == regular {
				heard = ev.Payload.Body
			}
		}
	}
	if !strings.Contains(heard, words.Thing) {
		t.Fatal("the regular never remarked, or not on the work:", heard)
	}
	t.Log(heard)
	for tries := 0; tries < 5; day++ {
		if !setUp(day) {
			continue
		}
		tries++
		if got := remarks(); len(got) != 0 {
			t.Fatal("remarked again with no more skill")
		}
	}
}
