// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A broken food chain leaves nobody short on easy or medium. On hard some
// larders aren't filled, and the rations can run out.
func TestSomeGoShortOnHard(t *testing.T) {
	t.Parallel()
	for _, level := range []string{Easy, Medium, Hard, SuperHard} {
		setup := fullTown(TownSetup{Town: TownLarge, Difficulty: level})
		c, err := setup.NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		b := c.town
		day := int64(1)
		for !b.rationDay(day) {
			if day++; day > 60 {
				t.Fatal("no food chain broke")
			}
		}
		missed := 0
		for _, h := range b.Homes {
			if b.larderMissed(h.FloorID, day) {
				missed++
			}
			if b.larderMissed(h.FloorID, day+1) && !b.rationDay(day+1) {
				t.Fatal("short on an ordinary day")
			}
		}
		hard := level == Hard || level == SuperHard
		t.Log(level, "homes", len(b.Homes), "missed", missed, "rations", b.rationsLeft(day))
		if hard != (missed > 0) || missed > len(b.Homes)*2/3 || hard != (b.rationsLeft(day) > 0) {
			t.Error(level, "missed", missed, "rations", b.rationsLeft(day))
		}
		if !hard {
			continue
		}
		me := b.playerID()
		moveTo(b, me, Placement{Cell: b.hall().Entry})
		b.now = tickAt(day, int64(b.number(kitchenNoon))+5)
		withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.AteBy, e.Hungry = false, 0, 0, true })
		left := b.rationsLeft(day)
		e := b.Entities[me]
		b.ateAtKitchen(Event{Kind: "kitchen_meal", ActorID: me, Tick: b.now, Payload: EventPayload{Body: "ration"}}, &e)
		if b.rationsLeft(day) != left-1 {
			t.Error("rations", left, b.rationsLeft(day))
		}
		b.RationsGiven = left
		if _, failure := b.planKitchen(me); failure == nil || failure.code != "action_unavailable" {
			t.Error("a ration from nowhere", failure)
		}
		if err := b.Validate(); err != nil {
			t.Error(err)
		}
	}
}
