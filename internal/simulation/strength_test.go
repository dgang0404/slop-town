// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

// Everyone starts with a strength: the player's from the difficulty, the
// workers' strong from their work, and the others' from the seed. The crate
// holds a sack of flour.
func TestStrengthStarts(t *testing.T) {
	t.Parallel()
	for level, want := range map[string]int{Easy: 6, Medium: 5, Hard: 4, SuperHard: 3, SuperDuperDuperDuperHard: 3} {
		b := tableTown(t, level).town
		if got := b.Entities["town/player"].Strength; got != want {
			t.Fatal(level, got)
		}
		for id, lo := range map[string][2]int{"town/baker": {5, 8}, "town/porter": {5, 8}, "town/guest": {2, 7}, "town/clerk": {2, 7}} {
			if got := b.Entities[id].Strength; got < lo[0] || got > lo[1] {
				t.Fatal(level, id, got)
			}
		}
		if flour := b.Entities["town/flour"]; flour.Weight != flourSackWeight || flour.Placement.HolderID != "town/object-1" || b.weightOf(b.Entities["town/object-2"]) != 1 {
			t.Fatal(flour)
		}
	}
	if b := secondTableTown(t, false).town; b.Entities["town/player"].Strength != 0 || b.Entities["town/flour"].Kind != "" {
		t.Fatal("a practice town has strength")
	}
}

// crateTown puts the player beside the open crate with a given strength.
func crateTown(t *testing.T, strength int) *Coordinator {
	t.Helper()
	c, err := (TownSetup{PreviousPracticeStaff: true, Practice: true, SecondTable: true, MinuteClock: true}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	b := c.town
	holder := b.SupplyHolder
	if holder == "" {
		holder = b.supplyHolderID()
	}
	crate := b.Entities[holder]
	crate.Open = true
	b.Entities[holder] = crate
	if _, ok := b.Entities["town/flour"]; !ok {
		b.Entities["town/flour"] = SpatialEntity{Name: "sack of flour", Kind: Item, Portable: true, Weight: flourSackWeight, Placement: Placement{HolderID: holder}}
	}
	beside := crate.Placement.Cell
	beside.Y++
	moveTo(b, "town/player", Placement{Cell: beside})
	withTraits(b, "town/player", func(e *SpatialEntity) { e.Strength = strength })
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
	return c
}

func take(c *Coordinator, id, request string) Result {
	return c.Submit("town/player", spatialProposal(c, request, ActionTake, ActionArgs{Target: id}))
}

// Nobody lifts anything heavier than their strength, or carries more in all.
func TestStrengthLimitsWhatYouCarry(t *testing.T) {
	t.Parallel()
	c := crateTown(t, 5)
	if r := take(c, "town/flour", "weak"); r.Status == "accepted" || r.Message != "The sack of flour is too heavy for you to lift." {
		t.Fatal(r)
	}
	c = crateTown(t, 6)
	if r := take(c, "town/flour", "strong"); r.Status != "accepted" {
		t.Fatal(r)
	}
	spoon := c.town.startingUtensilID()
	if _, ok := c.town.Entities[spoon]; !ok {
		spoon = url.PathEscape(c.town.WorldID) + "/spoon"
	}
	if r := take(c, spoon, "full"); r.Status == "accepted" || !strings.Contains(r.Message, "can't carry") {
		t.Fatal(r)
	}
	if r := c.Submit("town/player", spatialProposal(c, "drop", ActionDrop, ActionArgs{Target: "town/flour"})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if r := take(c, spoon, "light"); r.Status != "accepted" {
		t.Fatal(r)
	}
	// Someone given more than they can carry can't take it.
	b := c.town
	b.Entities["town/pebble"] = SpatialEntity{Name: "pebble", Kind: Item, Portable: true, Placement: Placement{HolderID: "town/baker"}}
	withTraits(b, "town/baker", func(e *SpatialEntity) { e.Strength = 1 })
	moveTo(b, "town/baker", b.Entities["town/player"].Placement)
	if r := c.Submit("town/player", spatialProposal(c, "give", ActionGive, ActionArgs{Target: "town/object-2", Container: "town/baker"})); r.Status == "accepted" ||
		r.Message != "The baker can't carry the "+utensilName(b)+" as well as everything they have." {
		t.Fatal(r)
	}
}

// Lifting something heavy for you and kneading are practice, at most one
// session an hour; enough sessions raise strength a level.
func TestStrengthGrowsWithWork(t *testing.T) {
	t.Parallel()
	scenario(t)
	c := crateTown(t, 6)
	for i := range c.town.sessionsFor(6) {
		if r := take(c, "town/flour", fmt.Sprint("lift-", i)); r.Status != "accepted" {
			t.Fatal(r)
		}
		if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("put-", i), ActionPut, ActionArgs{Target: "town/flour", Container: "town/object-1"})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if i == 0 {
			// Lifting it again straight away doesn't count twice.
			take(c, "town/flour", "again")
			c.Submit("town/player", spatialProposal(c, "put-again", ActionPut, ActionArgs{Target: "town/flour", Container: "town/object-1"}))
			if p := c.town.Entities["town/player"]; p.StrengthPractice != 1 {
				t.Fatal("an hour's practice counted twice", p.StrengthPractice)
			}
		}
		for m := range strengthPracticeGap {
			if r := c.Submit("town/player", spatialProposal(c, fmt.Sprint("wait-", i, "-", m), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
	}
	if p := c.town.Entities["town/player"]; p.Strength != 7 || p.StrengthPractice != 0 {
		t.Fatal(p.Strength, p.StrengthPractice)
	}
	// Light things are no practice.
	before := c.town.Entities["town/player"].StrengthPractice
	take(c, "town/object-2", "spoon")
	if c.town.Entities["town/player"].StrengthPractice != before {
		t.Fatal("a spoon trained strength")
	}
	// Kneading at the prep bench is practice too.
	b := c.town
	moveTo(b, "town/player", Placement{Cell: b.PrepCell})
	moveTo(b, "town/baker", Placement{Cell: b.Entities["town/door"].Placement.Cell})
	if r := c.Submit("town/player", spatialProposal(c, "knead", ActionKnead, ActionArgs{})); r.Status != "accepted" {
		t.Fatal(r)
	}
	if b := c.town; b.Entities["town/player"].StrengthPractice != before+1 {
		t.Fatal("kneading didn't train strength")
	}
	if !restores(t, c.town, c) {
		t.Fatal("strength practice doesn't restore")
	}
}

// The mirror shows strength with the rest of your hidden numbers.
func TestTheMirrorShowsStrength(t *testing.T) {
	t.Parallel()
	b := feelingsTown(t, 42).town
	reading := strings.Join(b.mirrorReading("town/player").Lines(), "\n")
	if !strings.HasPrefix(reading, "Strength: 4 of 10.\n") {
		t.Fatal(reading)
	}
}

// A save with an impossible strength or weight is rejected.
func TestBrokenStrengthIsRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Town){
		"too strong":       func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.Strength = 11 }) },
		"weight on person": func(b *Town) { withTraits(b, "town/guest", func(e *SpatialEntity) { e.Weight = 3 }) },
		"strong spoon":     func(b *Town) { withTraits(b, "town/object-2", func(e *SpatialEntity) { e.Strength = 3 }) },
		"overloaded":       func(b *Town) { moveTo(b, "town/flour", Placement{HolderID: "town/player"}) },
		"practice full": func(b *Town) {
			withTraits(b, "town/player", func(e *SpatialEntity) { e.StrengthPractice = b.sessionsFor(e.Strength) })
		},
	} {
		b := feelingsTown(t, 42).town
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
