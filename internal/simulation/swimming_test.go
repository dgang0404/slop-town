// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// townBaths is a big town's baths, and people put at the poolside, free.
func townBaths(t *testing.T, seed int64) (*Coordinator, *Business, []string) {
	t.Helper()
	c := townWith(t, seed, TownLarge, 0, -1, nil)
	b := c.town
	var baths *Business
	for i := range b.Businesses {
		if bz := &b.Businesses[i]; bz.Kind == bathsKind {
			if baths != nil || bz.Worker == "" {
				t.Fatal("two baths, or nobody to look after them")
			}
			baths = bz
		}
	}
	if baths == nil {
		t.Fatal("no baths")
	}
	for day := int64(2); day < 9; day++ {
		if b.now = tickAt(day, 13*60); b.shopOpen(baths, b.now) {
			break
		}
	}
	c.clock.tick = b.now
	var there []string
	for _, id := range b.sortedActors() {
		if len(there) == 24 || b.isChild(id) || worksAt(baths, id) || !b.isTownsfolk(id) && id != b.playerID() {
			continue
		}
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil = false, 0, 0, "", 0
			e.WokeAt, e.AteBy, e.Hungry, e.Fatigue = b.now-6*60, b.now, false, 0
		})
		moveTo(b, id, Placement{Cell: baths.Entry})
		if b.maySwim(id) {
			there = append(there, id)
		}
	}
	if len(there) < 8 || !slices.Contains(there, b.playerID()) {
		t.Fatal("free at the poolside:", there)
	}
	return c, baths, there
}

// Lengths practise swimming and fitness; a dive goes well or badly and is
// felt; a race takes both of them the same time, once a day.
func TestTheSwimmingBaths(t *testing.T) {
	t.Parallel()
	c, _, there := townBaths(t, 7)
	b := c.town
	do := func(id string, effect spatialEffect, no *actionFailure) string {
		t.Helper()
		if no != nil || effect.message == "" || strings.ContainsAny(effect.message, "{}|") {
			t.Fatal(id, no, effect.message)
		}
		b.Entities[id] = effect.entity
		b.swam(Event{Kind: effect.kind, ActorID: id, Tick: b.now, Payload: effect.payload})
		return effect.payload.Verdict
	}
	swimmer := there[1]
	before := b.Entities[swimmer]
	effect, no := b.planSwim(swimmer, before, "")
	do(swimmer, effect, no)
	if after := b.Entities[swimmer]; after.Record.Skills[swimmingSkill].Practice == 0 || after.Walking == before.Walking && after.WalkingPractice == before.WalkingPractice || !b.residentBusy(swimmer, b.now) || b.maySwim(swimmer) {
		t.Error("lengths did nothing:", after.Record.Skills, after.Walking, after.WalkingPractice, after.BusyUntil)
	}
	answers := map[string]int{}
	for _, id := range there[2:8] {
		effect, no := b.planSwim(id, b.Entities[id], diveBody)
		answers["dive "+do(id, effect, no)]++
	}
	rest := there[8:]
	for i := 0; i+1 < len(rest); i += 2 {
		id, other := rest[i], rest[i+1]
		if !b.canRace(id, other) {
			t.Fatal(id, "can't race", other)
		}
		effect, no := b.planRace(id, b.Entities[id], other)
		verdict := do(id, effect, no)
		answers["race "+verdict]++
		if raced := verdict != "no"; b.residentBusy(id, b.now) != raced || b.residentBusy(other, b.now) != raced || raced && b.Entities[id].BusyUntil != b.Entities[other].BusyUntil {
			t.Error("the time a race takes:", verdict, b.Entities[id].BusyUntil, b.Entities[other].BusyUntil)
		}
		if b.canRace(id, other) || b.canRace(other, id) {
			t.Error("asked twice in a day")
		}
	}
	t.Log(answers)
	if err := b.Validate(); err != nil {
		t.Error(err)
	}
}

// The player swims, dives and races there through the same door as anything
// else, it's on offer only there, and it's saved.
func TestThePlayerSwims(t *testing.T) {
	t.Parallel()
	c, _, there := townBaths(t, 42)
	b := c.town
	me := b.playerID()
	offered := func() (out []ActionKind) {
		view, err := b.Observe(Scope{"town", "main"}, me)
		if err != nil {
			t.Fatal(err)
		}
		add := func(a ActionKind, _ ActionArgs) { out = append(out, a) }
		b.moreActions(view, add, func(a ActionKind, args ActionArgs) {})
		return
	}
	if !slices.Contains(offered(), ActionSwim) {
		t.Error("swimming isn't on offer at the poolside")
	}
	for i, how := range []string{diveBody, ""} {
		r := c.Submit(player, spatialProposal(c, "swim-"+string(rune('a'+i)), ActionSwim, ActionArgs{Body: how}))
		if r.Status != "accepted" {
			t.Fatal(how, r)
		}
		t.Log(r.Message)
		for n := 0; c.town.residentBusy(me, c.town.now) && n < 40; n++ {
			if r := c.Submit(player, spatialProposal(c, "on-"+how+string(rune('a'+n)), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
	}
	if c.town.Entities[me].Record.Skills[swimmingSkill].Practice == 0 {
		t.Error("the player's swim was no practice")
	}
	if err := c.town.Validate(); err != nil {
		t.Error(err)
	}
	b = c.town
	moveTo(b, me, Placement{Cell: b.Businesses[0].Outside})
	if slices.Contains(offered(), ActionSwim) || b.canRace(me, there[1]) {
		t.Error("swimming in the street")
	}
}

// Some townsfolk are swimmers: they make a day's outing of the baths now and
// then, and go in once they're there. The rest leave it alone.
func TestTownsfolkSwim(t *testing.T) {
	t.Parallel()
	c, baths, there := townBaths(t, 7)
	b := c.town
	swimmers, went, in := 0, 0, map[ActionKind]int{}
	for _, id := range there {
		if id == b.playerID() {
			continue
		}
		takes, goes := b.takesToWater(id), false
		for day := int64(2); day < 30; day++ {
			goes = goes || b.swimErrandFor(id, tickAt(day, 13*60)) == baths.FloorID
		}
		if goes && !takes {
			t.Error("someone who doesn't swim goes to the baths")
		}
		if takes {
			swimmers++
		}
		if goes {
			went++
		}
		for tick := b.now; tick < b.now+200; tick++ {
			if effect := b.swimTurn(id, tick, spatialEffect{}); effect.kind != "" {
				in[effect.entity.BusyWith]++
				if !takes {
					t.Error("someone who doesn't swim went in")
				}
				break
			}
		}
	}
	t.Log("of", len(there), "swimmers", swimmers, "went", went, "in", in)
	if swimmers == 0 || went == 0 || in[ActionSwim]+in[ActionRace] == 0 {
		t.Error("nobody swims")
	}
}
