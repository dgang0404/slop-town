// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Breakfast skippers may eat during a break. Someone still unfed in
// the evening has supper at home. A player going without feels weaker.
func TestHungerOnceADay(t *testing.T) {
	t.Parallel()
	var c *Coordinator
	skipper := ""
	for seed := range int64(20) {
		c = townWith(t, seed, TownVillage, 0, -1, nil)
		for n := 1; n <= c.town.townsfolkCount() && skipper == ""; n++ {
			if id := c.town.TownsfolkID(n); c.town.skipsBreakfast(id) && !c.town.worksShifts(id) { // No meal break at work.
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
	// With no intervening meal the same person still seeks supper.
	b := c.town
	home := b.homeOf(skipper)
	store := b.larderOn(home.FloorID)
	b.stockLarders(1)
	hungryAtHome := b.Entities[skipper]
	hungryAtHome.AteBy = 0
	hungryAtHome.Placement.Cell = b.Entities[store].Placement.Cell
	pantry := b.Entities[store]
	wasOpen := pantry.Open
	pantry.Open = true
	b.Entities[store] = pantry
	action := ActionKind("")
	_, ok := b.supper(skipper, hungryAtHome, tickAt(1, b.supperMinute(skipper, 1)), store, func(p Proposal) spatialEffect { action = p.Action; return spatialEffect{} })
	if !ok || action != ActionEat {
		t.Fatal("no supper when still unfed")
	}
	pantry.Open = wasOpen
	b.Entities[store] = pantry
	for minute := range minutesPerDay + 180 { // Until eight on day two.
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("h-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if minute == 17*60 { // Ten at night, after even a late supper.
			if e := c.town.Entities[skipper]; e.AteBy <= e.WokeAt || e.Hungry {
				t.Fatal("no meal after missing breakfast", e.AteBy)
			}
		}
	}
	b = c.town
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
}
