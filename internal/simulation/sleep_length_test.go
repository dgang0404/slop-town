// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// How long someone sleeps: a long night leaves them groggy for the morning,
// a short one or a nap counts partly, and a whole day awake exhausts them.
func TestSleepLengthRules(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	id := b.TownsfolkID(1)
	base := b.Entities[id]
	base.WokeAt, base.RestedAt, base.Groggy, base.Exhausted = 100, 0, false, false

	long := base
	long.SleptAt = 1000
	b.wokeFromNight(&long, awakeFrom(base), 1000+11*60)
	if !long.Groggy || long.RestedAt != 1000+11*60 || long.SleptAt != 0 {
		t.Fatal("eleven hours asleep", long.Groggy, long.RestedAt, long.SleptAt)
	}
	fair := base
	fair.SleptAt, fair.Exhausted = 1000, true
	b.wokeFromNight(&fair, awakeFrom(base), 1000+8*60)
	if fair.Groggy || fair.Exhausted || fair.RestedAt != 1000+8*60 {
		t.Fatal("eight hours asleep", fair)
	}
	short := base // Two hours, woken: counted as a nap, four hours more awake.
	short.SleptAt = 1000
	b.wokeFromNight(&short, awakeFrom(base), 1000+2*60)
	if short.Groggy || short.RestedAt != 100+4*60 {
		t.Fatal("a short night", short.RestedAt)
	}

	// A whole day awake exhausts; a nap holds it off a while, and a night puts it right.
	b.Entities[id] = base
	b.sleepLengthTurn(base.WokeAt + minutesPerDay - 1)
	if b.Entities[id].Exhausted {
		t.Fatal("exhausted before a day awake")
	}
	b.sleepLengthTurn(base.WokeAt + minutesPerDay)
	tired := b.Entities[id]
	if !tired.Exhausted || b.dulled(id) == 0 {
		t.Fatal("a day awake, and not exhausted")
	}
	before := b.noticing(id)
	if b.actionMinutes(id, ActionKnead, 0) != 2*longActionMinutes[ActionKnead] || b.actionMinutes(id, ActionRest, 0) != longActionMinutes[ActionRest] {
		t.Fatal("exhausted, kneading isn't slower")
	}
	napper := tired
	napper.SleptAt = base.WokeAt + minutesPerDay
	b.napped(&napper, awakeFrom(napper), napper.SleptAt+4*60)
	if napper.Exhausted || napper.RestedAt != base.WokeAt+8*60 {
		t.Fatal("a four-hour nap after a day awake", napper.Exhausted, napper.RestedAt)
	}
	missed := 0
	for seq := range uint64(40) {
		if b.missesWords(id, seq) {
			missed++
		}
	}
	if missed < 10 || missed > 30 {
		t.Fatal("exhausted, missing words", missed, "of 40")
	}

	// Grogginess lifts after the first three hours awake.
	groggy := base
	groggy.Groggy, groggy.WokeAt = true, 2000
	b.Entities[id] = groggy
	b.sleepLengthTurn(2000 + groggyFor - 1)
	if !b.Entities[id].Groggy || b.noticing(id) >= 2*groggy.Perception {
		t.Fatal("groggy too briefly, or not dull", before)
	}
	b.sleepLengthTurn(2000 + groggyFor)
	if b.Entities[id].Groggy {
		t.Fatal("still groggy after the morning")
	}
	b.Entities[id] = base
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// The player naps and sleeps by the same rules, and feels it.
func TestNappingAndOversleeping(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	n := 0
	submit := func(action ActionKind, minutes int) Result {
		n++
		return c.Submit(player, spatialProposal(c, fmt.Sprint("z-", n), action, ActionArgs{Minutes: minutes}))
	}
	bed := b.Entities[b.WorldID+"/bed"]
	moveTo(b, player, Placement{Cell: bed.Placement.Cell})
	for _, bad := range []struct {
		action  ActionKind
		minutes int
	}{{ActionNap, 5 * 60}, {ActionSleep, 4 * 60}, {ActionSleep, 15 * 60}} {
		if r := submit(bad.action, bad.minutes); r.Status == "accepted" {
			t.Fatal("slept", bad, r)
		}
	}

	// A two-hour nap: asleep throughout, the day goes on, and it counts partly.
	me := b.Entities[player]
	woke, quality := me.WokeAt, me.SleepQuality
	start := c.clock.Tick()
	r := submit(ActionNap, 2*60)
	if r.Status != "accepted" || r.Message != "You settle down for a nap." || !c.town.Entities[player].Asleep {
		t.Fatal("nap", r)
	}
	for r.ContinueWalk {
		r = submit(ActionNap, 2*60)
	}
	me = c.town.Entities[player]
	if r.Message != "You wake from your nap." || c.clock.Tick()-start != 2*60 || me.Asleep {
		t.Fatal("waking from a nap", r.Message, c.clock.Tick()-start)
	}
	if me.WokeAt != woke || me.SleepQuality != quality || me.RestedAt <= woke || me.SleptAt != 0 {
		t.Fatal("a nap counted as a night", me.WokeAt, me.SleepQuality, me.RestedAt)
	}

	// Eleven hours asleep: groggy on waking, and felt.
	r = submit(ActionSleep, 11*60)
	for r.ContinueWalk {
		r = submit(ActionSleep, 11*60)
	}
	me = c.town.Entities[player]
	if !strings.HasSuffix(r.Message, "You've slept too long.") || !me.Groggy || me.WokeAt != c.clock.Tick() {
		t.Fatal("oversleeping", r.Message, me.Groggy)
	}
	view, err := c.town.Observe(c.scope, player)
	if err != nil || !strings.Contains(view.Text, "You're groggy.") {
		t.Fatal("groggy isn't felt:", view.Text, err)
	}
	if !restores(t, c.town, c) {
		t.Fatal("rejected the save")
	}

	// A day awake: exhausted, and felt.
	for minute := range minutesPerDay {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("w-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
	}
	view, err = c.town.Observe(c.scope, player)
	if err != nil || !strings.Contains(view.Text, "You're exhausted.") || strings.Contains(view.Text, "You're groggy.") {
		t.Fatal("exhaustion isn't felt:", view.Text, err)
	}
	b = c.town // The townsfolk slept the night through, so none of them is.
	for n := 1; n <= b.townsfolkCount(); n++ {
		if e := b.Entities[b.TownsfolkID(n)]; e.Exhausted || e.Groggy {
			t.Fatal(e.Name, "exhausted", e.Exhausted, "groggy", e.Groggy)
		}
	}
	for id, e := range b.Entities { // The street cast and the law too.
		if id != player && e.Kind == Actor && !e.Dead && e.Exhausted {
			t.Fatal(id, "is exhausted after a night")
		}
	}
}
