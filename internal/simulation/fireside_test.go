// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// The player tells a story or sings by the inn's fire, once an evening, and
// not by day or from the street. Those there like it more or less, and a good
// turn is news.
func TestStoriesAndSongsByTheFire(t *testing.T) {
	t.Parallel()
	c, bz := townWithInn(t, 7)
	b := c.town
	me := b.playerID()
	var other string
	for _, id := range b.sortedActors() {
		if b.innCould(id) {
			other = id
			break
		}
	}
	free := func(id string) {
		withTraits(b, id, func(e *SpatialEntity) {
			e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil, e.FiresideDay = false, 0, 0, "", 0, 0
		})
	}
	b.now = tickAt(2, 20*60)
	free(me)
	if b.mayTakeTurn(me) {
		t.Error("from outside")
	}
	moveTo(b, me, Placement{Cell: bz.Entry})
	if b.now = tickAt(2, 14*60); b.mayTakeTurn(me) {
		t.Error("in the afternoon")
	}
	verdicts, liked := map[string]int{}, map[string]int{}
	for n := int64(0); n < 120; n++ {
		b.now = tickAt(2, 19*60) + n
		sort := []ActionKind{ActionStory, ActionSong}[n%2]
		free(me)
		if n == 60 { // To an empty room, and then to somebody.
			moveTo(b, other, Placement{Cell: bz.Entry})
		}
		free(other)
		effect, no := b.planFireside(me, b.Entities[me], sort)
		if no != nil {
			t.Fatal(no.message)
		}
		if strings.ContainsAny(effect.message, "{}|") || strings.Contains(effect.message, "  ") {
			t.Error(effect.message)
		}
		if n%15 < 2 {
			t.Log(effect.payload.Verdict, effect.message)
		}
		verdict := effect.payload.Verdict
		verdicts[verdict]++
		if n >= 60 && b.fireLiked(other, me, sort, verdict, b.now) {
			liked[verdict]++
		}
		b.Entities[me] = effect.entity
		event := Event{Kind: firesideKind, ActorID: me, Tick: b.now, Payload: effect.payload}
		b.firesideTurned(event)
		if _, news := outingSeen(event); news != (verdict == fireWell) {
			t.Error("news of a turn that went", verdict)
		}
		if b.Entities[me].FiresideDay != 2 || b.mayTakeTurn(me) {
			t.Fatal("two turns in one evening")
		}
	}
	t.Log(verdicts, liked)
	if verdicts[fireWell] == 0 || verdicts[fireFair] == 0 || verdicts[fireFlat] == 0 {
		t.Error("it always goes the same way:", verdicts)
	}
	for day := int64(3); day < 40; day++ { // It takes a good many evenings.
		b.now = tickAt(day, 19*60)
		for _, sort := range []ActionKind{ActionStory, ActionSong} {
			b.firesideTurned(Event{Kind: firesideKind, ActorID: me, Tick: b.now, Payload: EventPayload{Body: string(sort), Verdict: fireFair}})
		}
	}
	if b.skillOf(me, storySkill) == 0 || b.skillOf(me, songSkill) == 0 {
		t.Error("nothing learned")
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Townsfolk go along of an evening, and some take a turn that the player,
// sitting there, hears.
func TestTownsfolkByTheFire(t *testing.T) {
	t.Parallel()
	c, bz := townWithInn(t, 7)
	b := c.town
	going := 0
	for day := int64(2); day < 5; day++ {
		b.now = tickAt(day, firesideFrom)
		for _, id := range b.sortedActors() {
			if _, _, ok := b.firesideTonight(id); ok {
				going++
				if b.isChild(id) || id == b.playerID() {
					t.Error("not theirs to go to", id)
				}
			}
		}
	}
	t.Log("evenings by the fire in three days:", going)
	if going == 0 {
		t.Fatal("nobody ever goes")
	}
	// One of them, already there with the player to hear, takes a turn sooner or later.
	turns := 0
	for day := int64(2); day < 40 && turns == 0; day++ {
		for _, id := range b.sortedActors() {
			b.now = tickAt(day, firesideFrom)
			from, _, ok := b.firesideTonight(id)
			if !ok {
				continue
			}
			b.now = tickAt(day, from+1)
			withTraits(b, id, func(e *SpatialEntity) {
				e.Asleep, e.WakeAt, e.PausedUntil, e.BusyWith, e.BusyUntil, e.TripKind, e.WalkWith = false, 0, 0, "", 0, "", nil
				e.Placement = Placement{Cell: bz.Entry}
			})
			withTraits(b, b.playerID(), func(e *SpatialEntity) { e.Asleep, e.Placement = false, Placement{Cell: bz.Entry} })
			effect := b.fireTurn(c.scope, id, spatialEffect{})
			if effect.kind != firesideKind {
				continue
			}
			turns++
			seen := b.firesideSeen(b.playerID(), Event{Kind: firesideKind, ActorID: id, Tick: b.now, Scope: c.scope, Payload: effect.payload})
			if t.Log(seen); seen == "" || strings.ContainsAny(seen, "{}|") {
				t.Error("the player there heard nothing:", seen)
			}
			break
		}
	}
	if turns == 0 {
		t.Error("nobody ever takes a turn")
	}
}
