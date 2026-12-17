// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Over a day, every townsperson comes out of their front door, walks up the
// street into the bakery, stays a while and goes home again, by the player's
// own commands; when each sets off and how long they stay come from the seed.
func TestTownsfolkVisitTheTown(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	homes := b.townsfolkCount()
	inside, out := map[string]bool{}, map[string]bool{}
	for minute := 0; minute < 11*60+30; minute++ {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if minute%15 == 0 && !restores(t, c.town, c) {
			t.Fatal("the town doesn't restore at minute", minute)
		}
		for n := 1; n <= homes; n++ {
			id := b.TownsfolkID(n)
			if b.isStaffMember(id) {
				continue // At work, then their evening (cast_homes.go).
			}
			at := c.town.Entities[id].Placement.Cell
			if c.town.inPlace(at, b.InteriorID) {
				inside[id] = true
			}
			if !c.town.atHome(at) {
				out[id] = true
			}
		}
	}
	kinds := map[string]int{}
	for _, e := range c.History() {
		if c.town.isTownsfolk(e.ActorID) && !c.town.isStaffMember(e.ActorID) {
			kinds[e.Kind]++
		}
	}
	// In a sized town, each chooses their outing by need (needs.go):
	// everyone who chose the bakery went in, and everyone who went out came home.
	chose, outings, seconds, looked := 0, 0, 0, 0
	for n := 1; n <= homes; n++ {
		id := b.TownsfolkID(n)
		if b.isStaffMember(id) {
			continue
		}
		if c.town.Entities[id].SecondOutDay > 0 {
			seconds++ // A free day's afternoon outing, home again too (days_off.go).
		}
		switch c.town.Entities[id].Outing {
		case b.InteriorID:
			chose++
			if !inside[id] {
				t.Fatal(id, "chose the bakery but never went in")
			}
		case outingHome:
		default:
			outings++
			if strings.HasPrefix(c.town.Entities[id].Outing, seekPrefix) && inside[id] {
				looked++ // Looking for a friend at the bakery, where the town gathers (seek.go).
			}
		}
	}
	// The master's morning forms can take them out and home once more (master.go).
	if chose == 0 || len(inside) != chose+looked || kinds["actor_went_home"] < chose+outings || kinds["actor_went_home"] > chose+outings+seconds+kinds["forms_practised"] || kinds["actor_moved"] == 0 {
		t.Fatal(len(inside), chose, outings, kinds)
	}
	noticed := 0
	for n := 1; n <= homes; n++ {
		id := b.TownsfolkID(n)
		e := c.town.Entities[id]
		if b.isStaffMember(id) {
			continue // Their evening is after the shift (cast_homes.go).
		}
		if e.VisitedDay != 1 || !c.town.atHome(e.Placement.Cell) {
			t.Fatal(id, "isn't home after their visit", e.Placement.Cell, e.VisitedDay)
		}
		if len(c.town.Notebooks[id]) > 0 {
			noticed++
		}
	}
	if noticed == 0 {
		t.Fatal("nobody out and about noticed anything")
	}
	if !restores(t, c.town, c) {
		t.Fatal("a day of outings doesn't restore")
	}
	// Each person's plan for the day comes from the seed.
	starts := map[int64]bool{}
	for n := 1; n <= homes; n++ {
		id := b.TownsfolkID(n)
		if b.isStaffMember(id) {
			continue // Out after their shift (cast_homes.go).
		}
		start, stay := b.outingStart(id, 1), b.visitLength(id, 1)
		longest := int64(longestVisit)
		if b.dayOff(id, 1) {
			longest = dayOutVisitMax // A free day's longer visits (days_off.go).
		}
		if start < outingEarliest || start > outingLatest || stay < shortestVisit || stay > longest || b.outingStart(id, 2) == start && b.outingStart(id, 3) == start {
			t.Fatal(id, start, stay)
		}
		starts[start] = true
	}
	if len(starts) < 2 {
		t.Fatal("everyone sets off at once")
	}
}

// Only the townsfolk keep visits, and only from the outings' version.
func TestBrokenOutingIsRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Town){
		"player visiting": func(b *Town) { withTraits(b, b.playerID(), func(e *SpatialEntity) { e.VisitedDay = 1 }) },
		"negative":        func(b *Town) { withTraits(b, b.TownsfolkID(1), func(e *SpatialEntity) { e.VisitUntil = -1 }) },
	} {
		b := townOf(t, 42, TownVillage, 0, nil).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// Out on the street, a townsperson can be talked to and introduced to, like anyone.
func TestMeetingATownsperson(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := townOf(t, 42, TownVillage, 0, nil)
	b := c.town
	id := b.TownsfolkID(1)
	beside := b.Entities[player].Placement.Cell
	beside.Y++
	moveTo(b, id, Placement{Cell: beside})
	if choices, err := b.DialogueChoices(c.scope, player, id); err != nil || len(choices) == 0 {
		t.Fatal(choices, err)
	}
	if r := c.Submit(player, spatialProposal(c, "hello", ActionIntroduce, ActionArgs{Target: id})); r.Status != "accepted" {
		t.Fatal(r)
	}
}

// Someone tired from walking only the street beyond the corner, where steps
// aren't tracked, still loads from a save, at every minute of the day.
func TestATownLoadsAllDay(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownCustom, 7, nil)
	for minute := range 600 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if !restores(t, c.town, c) {
			t.Fatal("the town doesn't load at minute", minute, c.town.Validate())
		}
	}
}

// The largest town a player can choose plays a day and loads from its save.
func TestTheLargestTown(t *testing.T) {
	t.Parallel()
	c := townOf(t, 42, TownCustom, MaxPopulation, nil)
	if len(c.town.Census()) != MaxPopulation {
		t.Fatal(len(c.town.Census()))
	}
	for minute := range 600 {
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(minute, r)
		}
		if minute%10 == 0 && !restores(t, c.town, c) {
			t.Fatal("the town doesn't load at minute", minute, c.town.Validate())
		}
	}
}
