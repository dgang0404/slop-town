// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A lesson costs the pupil, pays the teacher, counts as practice, and comes
// once a day. The same whether the player buys it, gives it, or neither.
func TestPaidCoaching(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	b.now = tickAt(3, 18*60)
	me := b.playerID()
	var folk []string
	for n := 1; n <= b.townsfolkCount() && len(folk) < 2; n++ {
		if id := b.TownsfolkID(n); !b.isChild(id) && !b.onShift(id) {
			folk = append(folk, id)
		}
	}
	good, new := folk[0], folk[1]
	at := b.hobbySpot("music")
	for _, id := range []string{me, good, new} {
		moveTo(b, id, Placement{Cell: at})
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.Money, e.BusyWith, e.BusyUntil, e.LessonDay, e.HeldUntil = false, 0, b.coins(200), "", 0, 0, 0
		})
	}
	specialist(b, good, "music", 9)
	specialist(b, new, "music", 2)
	specialist(b, me, "music", 2)
	has := func(action ActionKind, whom string) bool {
		found := false
		b.offerCoaching(me, whom, func(k ActionKind, a ActionArgs) { found = found || k == action && a.Body == "music" })
		return found
	}
	if !has(ActionLesson, good) || has(ActionLesson, new) || has(ActionCoach, new) {
		t.Fatal("offers", has(ActionLesson, good), has(ActionLesson, new), has(ActionCoach, new))
	}
	run := func(id string, action ActionKind, whom string) {
		t.Helper()
		effect, failure := b.planCoaching(id, b.Entities[id], action, whom, "music")
		if failure != nil {
			t.Fatal(action, failure)
		}
		b.Entities[id] = effect.entity
		b.coached(Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload})
	}
	total, mine, theirs := b.moneyTotal(), b.Entities[me].Money, b.Entities[good].Money
	run(me, ActionLesson, good)
	if h := b.Entities[me].Hobbies[0]; b.moneyTotal() != total || b.Entities[me].Money >= mine || b.Entities[good].Money <= theirs || h.Sessions != 1 && h.Skill != 3 {
		t.Error("a lesson bought", total, b.moneyTotal(), h)
	}
	b.now += 60
	if _, failure := b.planCoaching(me, b.Entities[me], ActionLesson, good, "music"); failure == nil {
		t.Error("two lessons in a day")
	}
	// The player gives one, on a day it's wanted.
	specialist(b, me, "music", 9)
	for day := int64(4); ; day++ {
		if day > 60 {
			t.Fatal("nobody ever wants a lesson")
		}
		b.now = tickAt(day, 18*60)
		if !b.onShift(new) && b.wouldPay(new, me, "music") {
			break
		}
	}
	if !has(ActionCoach, new) {
		t.Fatal("not on the menu")
	}
	mine = b.Entities[me].Money
	run(me, ActionCoach, new)
	if b.Entities[me].Money <= mine || b.moneyTotal() != total || b.Entities[new].LessonDay != townDay(b.now) {
		t.Error("a lesson given", mine, b.Entities[me].Money)
	}
	// Townsfolk buy from each other, and never from the player unasked.
	for range 60 {
		b.now += 24 * 60
		if args, ok := b.lessonTurn(new, "music"); ok {
			if args.Target != good {
				t.Fatal("bought from", args.Target)
			}
			run(new, ActionLesson, args.Target)
			if err := b.Validate(); err != nil {
				t.Error(err)
			}
			return
		}
	}
	t.Error("townsfolk never buy a lesson")
}
