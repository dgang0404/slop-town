// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// The player's perception comes from the difficulty; residents start from
// their old seeded aptitude, halved, so they notice what they did.
func TestPerceptionStarts(t *testing.T) {
	t.Parallel()
	for level, want := range map[string]int{Easy: 6, Medium: 5, Hard: 4, SuperHard: 3, SuperDuperDuperDuperHard: 3} {
		b := tableTown(t, level).town
		if got := b.Entities["town/player"].Perception; got != want {
			t.Fatal(level, got)
		}
		for _, id := range []string{"town/baker", "town/porter", "town/guest", "town/clerk"} {
			if got, from := b.Entities[id].Perception, max(perceptionAptitude(b.Seed, id)/2, 1); got != from || b.noticing(id) != max(2*(got+b.guard(id)), 1) { // Warmth shifts watchfulness (trait_effects.go).
				t.Fatal(level, id, got, from)
			}
		}
	}
	b := secondTableTown(t, false).town
	if b.Entities["town/player"].Perception != 0 || b.noticing("town/porter") != perceptionAptitude(b.Seed, "town/porter") {
		t.Fatal("a practice town uses perception")
	}
}

// From perception 7 sounds carry a square farther.
func TestKeenEarsHearFarther(t *testing.T) {
	t.Parallel()
	b := feelingsTown(t, 42).town
	const listener = "town/player"
	at := b.Entities[listener].Placement.Cell
	far := at
	for _, step := range []int{1, 2, 3, 4} {
		next := at
		next.Y = at.Y - step
		if !b.isFloorCell(next) || b.Cells[next.Y][next.X].Wall {
			break
		}
		far = next
	}
	reach := manhattanDistance(at, far) - 1
	if !b.soundReaches(far, at, reach+1) {
		t.Skip("no clear line for the check")
	}
	withTraits(b, listener, func(e *SpatialEntity) { e.Perception, e.Curious = keenEarsLevel-1, 5 })
	if b.withinEarshot(listener, far, reach) {
		t.Fatal("heard beyond reach")
	}
	withTraits(b, listener, func(e *SpatialEntity) { e.Perception = keenEarsLevel })
	if !b.withinEarshot(listener, far, reach) {
		t.Fatal("keen ears didn't hear a square farther")
	}
}

// From perception 8 someone hiding close by, the cover between, is seen;
// farther off, or with duller eyes, they stay hidden.
func TestSharpEyesSpotTheHidden(t *testing.T) {
	t.Parallel()
	const player, porter = "town/player", "town/porter"
	c := crateTown(t, 5)
	b := c.town
	// The crate in the middle of the shop floor, the porter crouched east of
	// it and the player west of it, both two squares apart.
	floor := b.Entities["town/object-1"].Placement.Cell
	crate, hide, stand := floor, floor, floor
	crate.X, crate.Y = 3, 1
	hide.X, hide.Y = 4, 1
	stand.X, stand.Y = 2, 1
	for _, cell := range []CellPosition{crate, hide, stand} {
		b.Cells[cell.Y][cell.X].Wall = false
	}
	moveTo(b, "town/object-1", Placement{Cell: crate})
	moveTo(b, porter, Placement{Cell: hide})
	withTraits(b, porter, func(e *SpatialEntity) { e.HiddenBehind = "town/object-1" })
	moveTo(b, player, Placement{Cell: stand})
	moveTo(b, "town/baker", Placement{Cell: CellPosition{FloorID: floor.FloorID, X: 4, Y: 3}})
	seen := func() bool {
		t.Helper()
		view, err := b.sightOf(c.scope, player)
		scene, err2 := c.Scene(player)
		if err != nil || err2 != nil || view.hasTarget(porter) != scene.hasTarget(porter) {
			t.Fatal("sight and the scene disagree", err, err2)
		}
		return view.hasTarget(porter)
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Perception = sharpEyesLevel - 1 })
	if seen() {
		t.Fatal("dull eyes saw past the cover")
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Perception = sharpEyesLevel })
	if !seen() {
		t.Fatal("sharp eyes didn't spot the porter behind the crate")
	}
	far := stand
	far.Y += 2
	if b.spotsHidden(player, far, hide) {
		t.Fatal("spotting reaches past two squares")
	}
	if b.ContentVersion = coordinationVersion; b.spotsHidden(player, stand, hide) {
		t.Fatal("spotted before perception existed")
	}
}

// Listening and examining are practice, at most one session an hour.
func TestLookingCloselyTrainsPerception(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := crateTown(t, 5)
	withTraits(c.town, player, func(e *SpatialEntity) { e.Perception = 5 })
	for i := range c.town.sessionsFor(5) {
		action, args := ActionListen, ActionArgs{}
		if i%2 == 1 {
			action, args = ActionExamine, ActionArgs{Target: "town/object-1"}
		}
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("look-", i), action, args)); r.Status != "accepted" {
			t.Fatal(r)
		}
		if i == 0 {
			c.Submit(player, spatialProposal(c, "listen-again", ActionListen, ActionArgs{}))
			if got := c.town.Entities[player].PerceptionPractice; got != 1 {
				t.Fatal("an hour's looking counted twice", got)
			}
		}
		for m := range strengthPracticeGap {
			c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", i, "-", m), ActionWait, ActionArgs{}))
		}
	}
	if p := c.town.Entities[player]; p.Perception != 6 || p.PerceptionPractice != 0 {
		t.Fatal(p.Perception, p.PerceptionPractice)
	}
	if !restores(t, c.town, c) {
		t.Fatal("perception practice doesn't restore")
	}
}

// The keepsake shows perception after coordination, and a broken one is rejected.
func TestBrokenPerceptionIsRejected(t *testing.T) {
	t.Parallel()
	b := feelingsTown(t, 42).town
	if reading := strings.Join(b.mirrorReading("town/player").Lines(), "\n"); !strings.Contains(reading, "Coordination: 4 of 10.\nPerception: 4 of 10.\n") {
		t.Fatal(reading)
	}
	for name, breakIt := range map[string]func(*Town){
		"too sharp":    func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.Perception = 11 }) },
		"seeing spoon": func(b *Town) { withTraits(b, "town/object-2", func(e *SpatialEntity) { e.Perception = 3 }) },
		"practice full": func(b *Town) {
			withTraits(b, "town/player", func(e *SpatialEntity) { e.PerceptionPractice = b.sessionsFor(e.Perception) })
		},
		"negative tick": func(b *Town) { withTraits(b, "town/player", func(e *SpatialEntity) { e.PerceptionTick = -1 }) },
	} {
		b := feelingsTown(t, 42).town
		breakIt(b)
		if err := b.Validate(); err == nil {
			t.Fatal(name, "was accepted")
		}
	}
}
