// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Everyone starts with a coordination: the player's from the difficulty, the
// baker's deft from shaping dough, the others' from the seed.
func TestCoordinationStarts(t *testing.T) {
	for level, want := range map[string]int{Easy: 6, Medium: 5, Hard: 4, SuperHard: 3, SuperDuperDuperDuperHard: 3} {
		b := tableTown(t, level).bakery
		if got := b.Entities["bakery/player"].Coordination; got != want {
			t.Fatal(level, got)
		}
		for id, r := range map[string][2]int{"bakery/baker": {4, 8}, "bakery/porter": {2, 8}, "bakery/guest": {2, 8}, "bakery/clerk": {2, 8}} {
			if got := b.Entities[id].Coordination; got < r[0] || got > r[1] {
				t.Fatal(level, id, got)
			}
		}
	}
	if b := secondTableTown(t, false).bakery; b.Entities["bakery/player"].Coordination != 0 {
		t.Fatal("a practice town has coordination")
	}
}

// Deft hands are harder to spot taking something discreetly, and clumsy ones
// easier; older towns are unaffected.
func TestCoordinationHidesADiscreetTake(t *testing.T) {
	b := feelingsTown(t, 42).bakery
	for coordination, want := range map[int]int{1: -8, 5: 0, 7: 4, 10: 10} {
		if got := b.stealthShift(SpatialEntity{Coordination: coordination}); got != want {
			t.Fatal(coordination, got)
		}
	}
	b.ContentVersion = charmVersion
	if b.stealthShift(SpatialEntity{Coordination: 10}) != 0 {
		t.Fatal("coordination counted before its version")
	}
}

// From coordination 7 the spoon goes down without its clatter; below, it clatters.
func TestDeftHandsSetThingsDownQuietly(t *testing.T) {
	for coordination, quiet := range map[int]bool{deftLevel - 1: false, deftLevel: true} {
		c := crateTown(t, 5)
		withTraits(c.bakery, "bakery/player", func(e *SpatialEntity) { e.Coordination = coordination })
		if r := take(c, "bakery/spoon", "take"); r.Status != "accepted" {
			t.Fatal(r)
		}
		r := c.Submit("bakery/player", spatialProposal(c, "drop", ActionDrop, ActionArgs{Target: "bakery/spoon"}))
		if r.Status != "accepted" || strings.Contains(r.Message, "without a sound") != quiet {
			t.Fatal(coordination, r.Message)
		}
		history := c.History()
		drop := history[len(history)-1]
		for _, e := range history {
			if e.Kind == "item_dropped" {
				drop = e
			}
		}
		if drop.Payload.Quiet != quiet || (len(c.bakery.soundsDuringAction(nil, drop, drop)) == 0) == !quiet {
			t.Fatal(coordination, drop.Payload)
		}
	}
}

// Fine work, such as a discreet take, is practice, at most one session an
// hour; four raise coordination a level.
func TestFineWorkTrainsCoordination(t *testing.T) {
	const player = "bakery/player"
	c := crateTown(t, 5)
	withTraits(c.bakery, player, func(e *SpatialEntity) { e.Coordination = 5 })
	for i := range c.bakery.sessionsFor(5) {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("quietly-", i), ActionDiscreetTake, ActionArgs{Target: "bakery/spoon"})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("back-", i), ActionPut, ActionArgs{Target: "bakery/spoon", Container: "bakery/crate"})); r.Status != "accepted" {
			t.Fatal(r)
		}
		if i == 0 {
			c.Submit(player, spatialProposal(c, "again", ActionDiscreetTake, ActionArgs{Target: "bakery/spoon"}))
			c.Submit(player, spatialProposal(c, "back-again", ActionPut, ActionArgs{Target: "bakery/spoon", Container: "bakery/crate"}))
			if got := c.bakery.Entities[player].CoordinationPractice; got != 1 {
				t.Fatal("an hour's fine work counted twice", got)
			}
		}
		for m := range strengthPracticeGap {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i, "-", m), ActionWait, ActionArgs{}))
		}
	}
	if p := c.bakery.Entities[player]; p.Coordination != 6 || p.CoordinationPractice != 0 {
		t.Fatal(p.Coordination, p.CoordinationPractice)
	}
	if !restores(t, c.bakery, c) {
		t.Fatal("fine work doesn't restore")
	}
}

// The keepsake shows coordination after charm, and a broken one is rejected.
func TestBrokenCoordinationIsRejected(t *testing.T) {
	b := feelingsTown(t, 42).bakery
	if reading := strings.Join(b.mirrorReading("bakery/player").Lines(), "\n"); !strings.Contains(reading, "Charm: 4 of 10.\nCoordination: 4 of 10.\n") {
		t.Fatal(reading)
	}
	for name, breakIt := range map[string]func(*Bakery){
		"too deft":      func(b *Bakery) { withTraits(b, "bakery/player", func(e *SpatialEntity) { e.Coordination = 11 }) },
		"deft spoon":    func(b *Bakery) { withTraits(b, "bakery/spoon", func(e *SpatialEntity) { e.Coordination = 3 }) },
		"practice full": func(b *Bakery) { withTraits(b, "bakery/player", func(e *SpatialEntity) { e.CoordinationPractice = b.sessionsFor(e.Coordination) }) },
		"negative tick": func(b *Bakery) { withTraits(b, "bakery/player", func(e *SpatialEntity) { e.CoordinationTick = -1 }) },
	} {
		b := feelingsTown(t, 42).bakery
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
