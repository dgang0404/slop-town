// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestNeedsSixStages(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		e := b.Entities[id]
		e.Asleep = false
		e.Hungry = false
		e.ToiletBy = 0
		e.ToiletWorse = 0
		e.WokeAt = 1
		b.Entities[id] = e
		if b.BodyModifier(id, 300) != 0 || !b.peckish(id, 481) {
			t.Fatal(id, "meal interval")
		}
		p := b.BodyModifier(id, 481)
		e.Hungry = true
		b.Entities[id] = e
		h := b.BodyModifier(id, 481)
		e.DaysUnfed = famishedFrom
		b.Entities[id] = e
		u := b.BodyModifier(id, 481)
		if !(u < h && h < p && p < 0) {
			t.Fatal(p, h, u)
		}
		e.Hungry = false
		e.DaysUnfed = 0
		e.AteBy = 482
		b.Entities[id] = e
		if b.BodyModifier(id, 481) != 0 {
			t.Fatal("meal failed")
		}
		e.ToiletBy = 2
		e.ToiletWorse = 3
		e.Exhausted = true
		b.Entities[id] = e
		if b.BodyModifier(id, 481) >= 0 {
			t.Fatal("missed other needs")
		}
	}
}

func TestActivitySixData(t *testing.T) {
	b := villageAt(t, Easy, 44).town
	if b.activity("new") != (Activity{}) {
		t.Fatal("unsafe default")
	}
	if err := b.Rules.merge(ActivityRules{Activities: map[string]Activity{"new": {Leave: "turn", FarFood: true}}, Needs: map[string]NeedRule{"cold": {ActionRest, []NeedStage{{10, 1, 2}, {20, 3, 4}}}}}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		e := b.Entities[id]
		e.WokeAt = 1
		b.Entities[id] = e
		loss := b.BodyModifier(id, 23)
		b.relieve(&e, ActionRest, 23)
		b.Entities[id] = e
		if b.BodyModifier(id, 23)-loss < 3 || !b.activity("new").FarFood {
			t.Fatal(id)
		}
	}
}

func TestNeedsSixResume(t *testing.T) {
	c := villageAt(t, Easy, 42)
	b := c.town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		e := b.Entities[id]
		e.BusyWith = ActionWater
		e.BusyUntil = 8
		e.WakeAt = 0
		e.Asleep = false
		e.ToiletBy, e.ToiletWorse = 1, 2
		if b.breakNeed(id, e, 2, "", false) != ActionToilet {
			t.Fatal(id)
		}
		b.pause(id, &e, ActionToilet, 3)
		beenToToilet(&e, 3)
		b.Entities[id] = e
		if !e.away(4) || e.away(5) || e.BusyUntil != 10 || !restores(t, b, c) {
			t.Fatal(id)
		}
		b.now = 5
		if effect, ok := b.busyMinute(id, ActionWater); !ok || effect.kind != "actor_waited" {
			t.Fatal("repeated the first minute")
		}
	}
}

func TestNeedsSixGames(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	for _, id := range []string{b.playerID(), b.TownsfolkID(1)} {
		e := b.Entities[id]
		e.Hungry = false
		e.Intellect = maxStat
		e.Asleep = false
		b.Entities[id] = e
		cards, darts := b.cardEdge(id), b.sportEdge("darts", id)
		_, _, ball := b.footballEdge(id)
		e.Hungry = true
		b.Entities[id] = e
		_, _, after := b.footballEdge(id)
		if b.cardEdge(id) >= cards || b.sportEdge("darts", id) >= darts || after >= ball {
			t.Fatal(id)
		}
		if b.breakNeed(id, e, 1, ActionCards, false) != "" || b.breakNeed(id, e, 1, ActionCards, true) == "" {
			t.Fatal("turn boundary")
		}
	}
}
