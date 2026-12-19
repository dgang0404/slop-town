// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"testing"
)

// Townsfolk eat breakfast at home with the player's actions, and close the
// larder after; a family eats together and is pleased by it.
func TestTownsfolkEatBreakfast(t *testing.T) {
	t.Parallel()
	c := townWith(t, 2, TownVillage, 0, -1, nil) // Seed 2 has a family of four.
	b := c.town
	// Until ten: some eat late (meal_habits.go). A family's pleasure at
	// eating together is looked for as they eat, before it fades.
	shared := 0
	for minute := range 3 * 60 {
		waitMinutes(t, c, 1, fmt.Sprint("breakfast-", minute))
		b = c.town
		for n := 1; n <= b.townsfolkCount(); n++ {
			id := b.TownsfolkID(n)
			if e := b.Entities[id]; e.AteBy == c.clock.Tick() && e.Pleased > 0 && len(b.homeOf(id).household()) > 1 {
				shared++
			}
		}
	}
	b = c.town
	ate := 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		id := b.TownsfolkID(n)
		e := b.Entities[id]
		if !b.ateToday(e, c.clock.Tick()) {
			continue
		}
		ate++
		if larder := b.larderOn(b.homeOf(id).FloorID); b.Entities[larder].Open && inReach(e.Placement.Cell, b.Entities[larder].Placement.Cell) {
			t.Fatal(id, "left the larder open")
		}
	}
	skip := 0
	for n := 1; n <= b.townsfolkCount(); n++ {
		if b.skipsBreakfast(b.TownsfolkID(n)) {
			skip++
		}
	}
	if ate < (b.townsfolkCount()-skip)/2 {
		t.Fatal("too few ate breakfast", ate, b.townsfolkCount())
	}
	if shared == 0 {
		t.Fatal("no family shared breakfast")
	}
	eaten := slices.ContainsFunc(c.History(), func(e Event) bool { return e.Kind == "item_eaten" && e.ActorID == b.TownsfolkID(1) })
	if !eaten && b.ateToday(b.Entities[b.TownsfolkID(1)], c.clock.Tick()) {
		t.Fatal("ate without an event")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Food in an open container within reach is eaten where it is; food in
// someone else's hands isn't.
func TestEatingWithinReach(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	player := b.playerID()
	coop := b.Entities[b.coopID()]
	p := b.Entities[player]
	p.Placement.Cell = coop.Placement.Cell
	b.Entities[player] = p
	var egg string
	for id, e := range b.Entities {
		if e.Placement.HolderID == b.coopID() {
			egg = id
			break
		}
	}
	if r := c.Submit(player, spatialProposal(c, "eat-egg", ActionEat, ActionArgs{Target: egg})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if !c.town.Entities[egg].Gone {
		t.Fatal("the egg wasn't eaten")
	}
}

func TestTheLarderFillsEachMorning(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.town
	stocked := 0
	for _, h := range b.Homes {
		if larder := b.larderOn(h.FloorID); larder != "" && eggsIn(b, larder) == b.number(pantryEggs) {
			stocked++
		}
	}
	if stocked == 0 {
		t.Fatal("no townsfolk larder stocked")
	}
}
