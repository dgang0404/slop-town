// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The seed runs each town forward for two to six years: households move in,
// couples court and marry, and townsfolk help, quarrel and are lied to. The
// same seed makes the same past; the town restores.
func TestHistoryBeforeDayOne(t *testing.T) {
	years := map[int]bool{}
	kinds := map[string]bool{}
	for seed := range int64(10) {
		c := townWith(t, seed, TownTown, 0, -1, nil)
		b := c.bakery
		if len(b.History) == 0 {
			t.Fatal(seed, "no history")
		}
		years[(b.History[0].Season+seasonsPerYear-1)/seasonsPerYear] = true
		for _, e := range b.History {
			kinds[e.Kind] = true
			if e.Kind == pastMarried && !b.Entities[e.Actor].Married {
				t.Fatal(seed, "a wedding for someone unmarried", e)
			}
			if b.isTownsperson(e.Actor) || b.isTownsperson(e.Other) {
				t.Fatal(seed, "the player or the four in the history", e)
			}
		}
		again := townWith(t, seed, TownTown, 0, -1, nil).bakery
		if strings.Join(again.Past(), "\n") != strings.Join(b.Past(), "\n") {
			t.Fatal(seed, "the same seed made another past")
		}
		if seed == 0 && !restores(t, b, c) {
			t.Fatal(b.Validate())
		}
	}
	for _, k := range pastKinds {
		if !kinds[k] {
			t.Fatal("nothing", k, "in ten towns")
		}
	}
	if len(years) < 3 {
		t.Fatal("the seed hardly varied the years", years)
	}
}

// Relationships and kept memories come from the history, and the memories
// have settled; a wedding is remembered and told.
func TestThePastShapesPeople(t *testing.T) {
	c := townWith(t, 4, TownTown, 0, -1, nil)
	b := c.bakery
	warmed, kept, settled := 0, 0, true
	for _, id := range b.grownTownsfolk() {
		e := b.Entities[id]
		for other := range e.Affection {
			if !b.isFamily(id, other) {
				warmed++
			}
		}
		for _, k := range e.Kept {
			kept++
			settled = settled && k.Settled && k.Tick < 0 && k.Sequence == 0
		}
	}
	if warmed == 0 || kept == 0 || !settled {
		t.Fatal("warmed", warmed, "kept", kept, "settled", settled)
	}
	var wed string
	for _, e := range b.History {
		if e.Kind == pastMarried {
			wed = e.Actor
		}
	}
	if wed == "" {
		t.Skip("nobody married in this town's past")
	}
	m, ok := b.strongestMemory(wed)
	if !ok {
		t.Fatal("no memory of the wedding")
	}
	withTraits(b, wed, func(e *SpatialEntity) {
		e.Kept = []KeptMemory{m}
		e.Pleased, e.Embarrassed, e.Irritated, e.Mood, e.MoodFade = 0, 0, 0, 0, 0
	})
	moveTo(b, player, Placement{Cell: b.Entities[wed].Placement.Cell})
	view, _ := b.Observe(c.scope, wed)
	x := b.answer(player, view, DialogueChoice{MindLine, mindWords})
	if m.Kind == memoryWed && x.Reply != "I keep thinking of the day I married "+b.Entities[b.Entities[wed].Partner].Name+"." || x.RecalledAt != m.Tick {
		t.Fatal(x.Reply, x.RecalledAt, m)
	}
	pleased := b.Entities[wed].Pleased
	b.advanceGroupFeelings([]Event{{Sequence: 40, Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: wed, Dialogue: x}}})
	if m.Feeling == feelPleased && b.Entities[wed].Pleased <= pleased {
		t.Fatal("telling an old memory brought nothing back")
	}
}

// The chronicle's past is told in seasons before the story.
func TestPastIsTold(t *testing.T) {
	if pastWhen(1) != "The year before the story, in winter" || pastWhen(4) != "The year before the story, in spring" || pastWhen(5) != "Two years before the story, in winter" {
		t.Fatal(pastWhen(1), pastWhen(4), pastWhen(5))
	}
	b := townWith(t, 4, TownTown, 0, -1, nil).bakery
	past := b.Past()
	if len(past) != len(b.History) || !strings.Contains(past[0], " years before the story, in ") {
		t.Fatal(past)
	}
}

// Broken histories, and history in older towns, are rejected.
func TestBrokenHistoryIsRejected(t *testing.T) {
	for name, breakIt := range map[string]func(*Bakery){
		"unknown kind":    func(b *Bakery) { b.History[0].Kind = "duel" },
		"too long ago":    func(b *Bakery) { b.History[0].Season = mostYears*seasonsPerYear + 1 },
		"after the start": func(b *Bakery) { b.History[len(b.History)-1].Season = 0 },
		"out of order":    func(b *Bakery) { b.History[0].Season, b.History[len(b.History)-1].Season = 1, 2 },
		"the player":      func(b *Bakery) { b.History[0].Actor = player },
		"empty":           func(b *Bakery) { b.History = []PastEvent{} },
		"a past memory, no history": func(b *Bakery) {
			b.ContentVersion = goalsVersion
			b.History = nil
		},
	} {
		b := townWith(t, 4, TownTown, 0, -1, nil).bakery
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
