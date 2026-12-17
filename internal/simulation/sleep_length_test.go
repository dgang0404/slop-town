// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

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
