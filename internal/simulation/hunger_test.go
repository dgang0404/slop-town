// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Townsfolk eat once a day, those who skip breakfast at supper, so they
// wake fed; the player, who hasn't eaten, is hungry after a day awake and
// feels it, weaker, until they eat.
func TestHungerOnceADay(t *testing.T) {
	var c *Coordinator
	skipper := ""
	for seed := range int64(20) {
		c = townWith(t, seed, TownVillage, 0, -1, nil)
		for n := 1; n <= c.town.townsfolkCount() && skipper == ""; n++ {
			if id := c.town.TownsfolkID(n); c.town.skipsBreakfast(id) {
				skipper = id
			}
		}
		if skipper != "" {
			break
		}
	}
	if skipper == "" {
		t.Fatal("nobody skips breakfast in twenty towns")
	}
	suppers := 0
	for minute := range minutesPerDay + 60 { // Until eight on day two.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("h-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if minute == 15*60 { // At ten at night: the one who skipped breakfast has had supper.
			if e := c.town.Entities[skipper]; e.AteBy > 0 && c.town.ClockMinute(e.AteBy-1) >= 18*60 {
				suppers++
			}
		}
	}
	b := c.town
	if suppers == 0 {
		t.Fatal("nobody ate supper")
	}
	hungry := 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		if b.Entities[b.TownsfolkID(n)].Hungry {
			hungry++
		}
	}
	if hungry > b.townsfolkCount()/4 {
		t.Fatal(hungry, "of", b.townsfolkCount(), "townsfolk woke hungry")
	}
	me := b.Entities[player]
	if !me.Hungry {
		t.Fatal("a day without food and the player isn't hungry")
	}
	view, err := b.Observe(c.scope, player)
	if err != nil || !strings.Contains(view.Text, "You're hungry.") {
		t.Fatal("hunger isn't felt:", view.Text, err)
	}
	if me.Strength > 1 && b.strengthNow(me) != me.Strength-1 {
		t.Fatal("hungry and no weaker")
	}
	egg := ""
	for id, e := range b.Entities {
		if e.Egg != "" && !e.Gone {
			egg = id
			break
		}
	}
	e := b.Entities[egg]
	e.Placement = Placement{HolderID: player}
	b.Entities[egg] = e
	if r := c.Submit(player, spatialProposal(c, "eat", ActionEat, ActionArgs{Target: egg})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if c.town.Entities[player].Hungry {
		t.Fatal("still hungry after eating")
	}
	if err := c.town.Validate(); err != nil {
		t.Fatal(err)
	}
	if old := (&Town{ContentVersion: hungerVersion - 1, MinuteClock: true, ClockRules: 99}); old.hungerOn() {
		t.Fatal("an older town gets hungry")
	}
}
