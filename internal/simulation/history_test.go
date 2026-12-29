// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// The seed runs each town forward for two to six years: households move in,
// couples court and marry, and townsfolk help, quarrel and are lied to. The
// same seed makes the same past; the town restores.
func TestHistoryBeforeDayOne(t *testing.T) {
	t.Parallel()
	years := map[int]bool{}
	kinds := map[string]bool{}
	for seed := range int64(10) {
		c := townWith(t, seed, TownTown, 0, -1, nil)
		b := c.town
		if len(b.History) == 0 {
			t.Fatal(seed, "no history")
		}
		years[(b.History[0].Season+seasonsPerYear-1)/seasonsPerYear] = true
		for _, e := range b.History {
			kinds[e.Kind] = true
			if e.Kind == pastMarried && !b.Entities[e.Actor].Married {
				t.Fatal(seed, "a wedding for someone unmarried", e)
			}
			// The staff are townsfolk with a past (staff.go); the player and the two at the table have none here.
			if !b.isTownsfolk(e.Actor) || e.Kind != pastMoved && !b.isTownsfolk(e.Other) {
				t.Fatal(seed, "the player or the two at the table in the history", e)
			}
		}
		again := townWith(t, seed, TownTown, 0, -1, nil).town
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
	t.Parallel()
	c := townWith(t, 4, TownTown, 0, -1, nil)
	b := c.town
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
	x := b.answer(player, view, DialogueChoice{Line: MindLine, Words: b.mindWords()})
	if m.Kind == memoryWed && x.Reply != "I keep thinking of the day I married "+b.theName(b.Entities[wed].Partner)+"." || x.RecalledAt != m.Tick {
		t.Fatal(x.Reply, x.RecalledAt, m)
	}
	pleased := b.Entities[wed].Pleased
	b.advanceGroupFeelings([]Event{{Sequence: 40, Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: wed, Dialogue: x}}})
	if m.Feeling == feelPleased && b.recallSteps(wed, m) > 0 && b.Entities[wed].Pleased <= pleased {
		t.Fatal("telling an old memory brought nothing back")
	}
}

// The chronicle's past is told in seasons before the story.
func TestPastIsTold(t *testing.T) {
	t.Parallel()
	b := townWith(t, 4, TownTown, 0, -1, nil).town
	if b.pastWhen(1) != "The year before the story, in winter" || b.pastWhen(4) != "The year before the story, in spring" || b.pastWhen(5) != "Two years before the story, in winter" {
		t.Fatal(b.pastWhen(1), b.pastWhen(4), b.pastWhen(5))
	}
	past := b.Past()
	if len(past) != len(b.History) || !strings.Contains(past[0], " years before the story, in ") {
		t.Fatal(past)
	}
}

// Broken histories, and history in older towns, are rejected.
func TestBrokenHistoryIsRejected(t *testing.T) {
	t.Parallel()
	for name, breakIt := range map[string]func(*Town){
		"unknown kind":    func(b *Town) { b.History[0].Kind = "duel" },
		"too long ago":    func(b *Town) { b.History[0].Season = mostYears*seasonsPerYear + 1 },
		"after the start": func(b *Town) { b.History[len(b.History)-1].Season = 0 },
		"out of order":    func(b *Town) { b.History[0].Season, b.History[len(b.History)-1].Season = 1, 2 },
		"the player":      func(b *Town) { b.History[0].Actor = player },
		"empty":           func(b *Town) { b.History = []PastEvent{} },
	} {
		b := townWith(t, 4, TownTown, 0, -1, nil).town
		breakIt(b)
		if b.Validate() == nil {
			t.Fatal(name, "was accepted")
		}
	}
}

// A couple's past fits their home and children: parents' wedding is before
// the years the town recalls, and a married couple who share a home courted
// and married before they moved in together.
func TestTheFamilyPastFits(t *testing.T) {
	t.Parallel()
	together, parents := 0, 0
	for seed := range int64(20) {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		season := map[string]map[string]int{}
		for _, e := range b.History {
			if season[e.Kind] == nil {
				season[e.Kind] = map[string]int{}
			}
			season[e.Kind][e.Actor] = e.Season
		}
		for _, id := range b.grownTownsfolk() {
			p := b.Entities[id].Partner
			if p == "" || p < id {
				continue
			}
			hasChildren := false
			for n := 1; n <= b.townsfolkCount(); n++ {
				hasChildren = hasChildren || slices.Contains(b.Entities[b.TownsfolkID(n)].Parents, id)
			}
			courted, wed := season[pastCourted][id], season[pastMarried][id]
			switch {
			case hasChildren:
				parents++
				if courted != 0 || wed != 0 {
					t.Fatal(seed, "parents courted or married in the town's recalled years", id, courted, wed)
				}
			case b.homeOf(id) == b.homeOf(p):
				moved := 0
				for _, e := range b.History {
					if e.Kind == pastMoved && b.homeOf(e.Actor) == b.homeOf(id) {
						moved = e.Season
					}
				}
				if courted == 0 {
					continue // Married before the years recalled.
				}
				together++
				if courted <= moved || b.Entities[id].Married && (wed <= moved || wed >= courted) {
					t.Fatal(seed, "a couple courted or married after moving in together", courted, wed, moved)
				}
			}
		}
	}
	if together == 0 || parents == 0 {
		t.Fatal("no couple to check:", together, parents)
	}
	for seed := range int64(20) {
		b := townWith(t, seed, TownTown, 0, -1, nil).town
		for _, e := range b.History {
			if e.Kind == pastMoved && b.isChild(e.Actor) {
				t.Fatal(seed, "a household went by a child's name", e)
			}
		}
	}
}
