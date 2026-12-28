// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Whatever there is in town can be made, and what it's made from leads back to
// something gathered (the owner, 27 December 2026).
func TestEverythingCanBeMade(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	raw := func(part string) bool {
		return slices.ContainsFunc(gatherings, func(g Gathering) bool { return g.Name == part })
	}
	var walk func(name string, deep int)
	walk = func(name string, deep int) {
		r := b.recipeFor(name)
		if r == nil || deep > 4 {
			t.Error("no way to make a", name, deep)
			return
		}
		craft := b.craftFor(name)
		if len(mendersOf[craft]) == 0 || !r.Stuff && len(momentsOf(craft)) < makeAsks {
			t.Error(name, "has no bench or no choices:", craft)
		}
		for _, part := range r.Parts {
			if b.kindOfThing(part) == nil {
				t.Error("nobody knows what a", part, "is")
			}
			if !raw(part) {
				walk(part, deep+1)
			}
		}
	}
	made, left := 0, []string{}
	grown := func(name string) bool { // Flowers, herbs and medicines are grown or brewed; the toilets are part of the building.
		k := b.kindOfThing(name)
		return k == nil || len(k.MadeOf) == 0
	}
	for _, k := range thingKinds {
		for _, name := range k.Names {
			if grown(name) {
				continue
			}
			switch {
			case slices.Contains(notMade, name) || raw(name):
				left = append(left, name)
			default:
				walk(name, 0)
				made++
			}
		}
	}
	for _, w := range b.CatalogWares {
		if !w.Food && !w.Drink && !grown(w.Name) && !raw(w.Name) && !slices.Contains(notMade, w.Name) {
			walk(w.Name, 0)
		}
	}
	t.Log(made, "things can be made; left out:", left)
	if b.recipeFor("purple nonsense chair") != nil || b.recipeFor("block of stone") != nil {
		t.Error("made what there isn't")
	}
	// What's made is offered by name, and none twice.
	for i := range b.Businesses {
		freeAt(b, b.playerID(), b.counterOf(&b.Businesses[i]))
		ideas := b.makingIdeas(b.playerID())
		if slices.Sort(ideas); len(slices.Compact(slices.Clone(ideas))) != len(ideas) {
			t.Error("offered twice at the", b.Businesses[i].Kind)
		}
	}
}

func TestMakingAThing(t *testing.T) {
	t.Parallel()
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	me := b.playerID()
	var bz *Business
	for i := range b.Businesses {
		if b.Businesses[i].Kind == "carpenter" || bz == nil && b.Businesses[i].Kind == "builders-yard" {
			bz = &b.Businesses[i]
		}
	}
	if bz == nil {
		t.Fatal("no bench for wood")
	}
	floor := bz.FloorID
	c.clock.tick = tickAt(3, 11*60)
	b.now = c.clock.tick
	freeAt(b, me, b.counterOf(bz))
	freeAt(b, bz.Worker, b.counterOf(bz))
	ready := func(b *Town, skill int, names ...string) {
		e := b.Entities[me]
		e.Strength, e.Coordination, e.Making = 10, 5, nil
		e.Hungry, e.DaysUnfed, e.WokeAt, e.AteBy, e.Exhausted, e.Groggy, e.Fatigue = false, 0, b.now-60, b.now, false, false, 0
		e.Record.Skills = map[string]Proficiency{"carpenter": {Skill: skill}}
		b.Entities[me] = e
		for item, x := range b.Entities {
			if x.Placement.HolderID == me {
				delete(b.Entities, item)
			}
		}
		for i, name := range names {
			b.Entities[fmt.Sprintf("town/part-%d", i)] = SpatialEntity{Kind: Item, Name: name, Portable: true, Material: map[bool]string{true: "iron", false: "pine"}[strings.Contains(name, "nails")], Placement: Placement{HolderID: me}}
		}
	}
	if here, open := b.makesAt(me, b.recipeFor("footstool")); !here || !open {
		t.Fatal("the bench isn't lent", here, open)
	}

	// A part short, and nothing's offered or made.
	ready(b, 0, "length of timber")
	if slices.Contains(b.makeable(me), ActionArgs{Body: "footstool"}) {
		t.Error("offered with no nails")
	}
	if _, no := b.planMake(me, b.Entities[me], "footstool"); no == nil || !strings.Contains(no.message, "bag of nails") {
		t.Error("made with no nails", no)
	}

	// Both parts, and two choices, through to the thing.
	ready(b, 0, "length of timber", "bag of nails")
	say := func(what string) {
		r := c.Submit("town/player", spatialProposal(c, "make-"+what, ActionMake, ActionArgs{Body: what}))
		b = c.town
		t.Log(what, r.Message)
		if r.Status != "accepted" || strings.ContainsAny(r.Message, "{}") || !restores(t, b, c) {
			t.Fatal(r.Status, r.Message, b.Validate())
		}
	}
	say("footstool")
	if len(b.TaskOptions(me)) != 3 || b.makingNow(me) == nil {
		t.Fatal("no choices", b.TaskOptions(me))
	}
	say("1")
	say("2")
	stools, parts := 0, 0
	for _, e := range b.Entities {
		if e.Placement.HolderID == me && !e.Gone {
			if e.Name == "footstool" && e.MadeBy == me && e.Material == "pine" {
				stools++
			} else if e.Name == "length of timber" || e.Name == "bag of nails" {
				parts++
			}
		}
	}
	if stools != 1 || parts != 0 || b.Entities[me].Making != nil || b.businessOn(floor) == nil {
		t.Fatal(stools, "stools,", parts, "parts left")
	}

	// The skilled do fine work more often, and rough work less.
	count := func(skill int) (tally [3]int) {
		for n := range int64(200) {
			b.now = tickAt(3, 600) + n
			ready(b, skill, "length of timber", "bag of nails")
			e := b.Entities[me]
			e.Making = &Making{Makes: "footstool", Cell: e.Placement.Cell, Began: b.now}
			b.Entities[me] = e
			effect, no := b.planMake(me, e, makeAuto)
			if no != nil {
				t.Fatal(no.message)
			}
			tally[effect.payload.Value]++
		}
		return tally
	}
	raw, able := count(0), count(8)
	t.Log("plain, rough, fine: a beginner", raw, "skilled", able)
	if able[finishFine] <= raw[finishFine] || able[finishRough] >= raw[finishRough] || raw[finishFine] == 0 {
		t.Error("skill doesn't show")
	}
	if finishPrice(10, SpatialEntity{Finish: finishRough}) >= 10 || finishPrice(10, SpatialEntity{Finish: finishFine}) <= 10 {
		t.Error("rough and fine sell for the same")
	}
}
