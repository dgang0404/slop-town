// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// A visit warms the one visited, by their nature and the seed, at most once
// each half hour for each visitor, so a long visit counts for more. A talk
// that isn't a visit warms nobody this way.
func TestAVisitWarmsTheVisited(t *testing.T) {
	t.Parallel()
	c := townOf(t, 8, TownTown, 0, nil)
	b := c.town
	ids := b.townsfolkIDs()
	tick := int64(3*24*60 + 4*60)
	day := townDay(tick)
	warmed, tried := 0, 0
	for i, listener := range ids {
		speaker := ids[(i+1)%len(ids)]
		talk := Event{Kind: "actors_conversed", Tick: tick, ActorID: speaker, Payload: EventPayload{Target: listener}}
		before := b.Entities[listener].Affection[speaker]
		b.visitWarmth(talk)
		if b.Entities[listener].VisitWarmed[speaker] != 0 || b.Entities[listener].Affection[speaker] != before {
			t.Fatal("a talk that isn't a visit warmed", listener)
		}
		e := b.Entities[speaker]
		original := e
		e.Outing, e.OutingDay, e.VisitedDay, e.VisitUntil = seekPrefix+listener, day, day, tick+60
		b.Entities[speaker] = e
		b.visitWarmth(talk)
		if b.Entities[listener].VisitWarmed[speaker] != tick {
			t.Fatal("the visit wasn't marked", listener)
		}
		tried++
		after := b.Entities[listener].Affection[speaker]
		if after > before {
			warmed++
		}
		b.visitWarmth(talk)
		if b.Entities[listener].Affection[speaker] != after {
			t.Fatal("warmed twice in a half hour", listener)
		}
		later := talk // Half an hour on, still keeping company: another chance.
		later.Tick += visitWarmEvery
		b.visitWarmth(later)
		if b.Entities[listener].VisitWarmed[speaker] != later.Tick {
			t.Fatal("no new chance half an hour on", listener)
		}
		b.Entities[speaker] = original
	}
	if warmed == 0 || warmed == tried {
		t.Fatal("warmed", warmed, "of", tried, "; want some and not all")
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreTown(data, "town", c.clock); err != nil {
		t.Fatal("doesn't restore:", err)
	}
	t.Log(warmed, tried)
}

// Liking and trust each fade a seeded four to eight days a step in a sized
// town, each person apart; prickly
// people are on their guard and warm people trusting; most of the street,
// a seeded quarter to third, is enough to be trusted by it.
func TestFriendshipsHoldAndWatchfulness(t *testing.T) {
	t.Parallel()
	b := townOf(t, 9, TownTown, 0, nil).town
	steps, trustSteps, apart := map[int]bool{}, map[int]bool{}, false
	for _, id := range b.townsfolkIDs() {
		step := b.affectionStepOf(id)
		if step < likingFadeMin || step > likingFadeMax {
			t.Fatal("liking fades outside four to eight days:", id, step)
		}
		steps[step] = true
		trust := b.trustStepOf(id)
		if trust < trustFadeMin || trust > trustFadeMax {
			t.Fatal("trust fades outside four to eight days:", id, trust)
		}
		trustSteps[trust] = true
		apart = apart || trust != step
		if share := b.trustedShare(id); share < trustedShareMin || share > trustedShareMax {
			t.Fatal("trusted share out of range:", id, share)
		}
		switch g := b.guard(id); {
		case b.prickly(id) && g != 1, b.warm(id) && g != -1, !b.prickly(id) && !b.warm(id) && g != 0:
			t.Fatal("watchfulness doesn't follow warmth:", id, g)
		}
	}
	if len(steps) < 2 || len(trustSteps) < 2 || !apart {
		t.Fatal("everyone's liking or trust fades alike, or trust with liking")
	}
	// Trusted by most of the street.
	id := b.townsfolkIDs()[0]
	others := b.townsfolkIDs()[1:]
	need := (len(others)*b.trustedShare(id) + 99) / 100
	for i, other := range others {
		e := b.Entities[other]
		if i < need {
			e.Trust = map[string]int{id: trustedLevel}
		} else {
			e.Trust = nil
		}
		b.Entities[other] = e
	}
	if !b.reached(id, goalTrusted) {
		t.Fatal("most of the street trusting isn't enough:", need, len(others))
	}
	e := b.Entities[others[0]]
	e.Trust = nil
	b.Entities[others[0]] = e
	if b.reached(id, goalTrusted) {
		t.Fatal("trusted by fewer than the share")
	}
}
