// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
	"testing"
)

// Wildlife follow-ups (follow-ups.md, part 3): a sighting is followed by
// what the animal does next and then its going, with where it lives; whoever
// saw it go knows its haunt on that street, and spots it there more easily
// after; townsfolk follow a watch the same way; and it all saves.
func TestWildlifeFollowsOn(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.Curious, e.Careful = false, 0, maxStat, maxStat })
	// Out on the street, looking until something's seen.
	moveTo(b, me, Placement{Cell: b.Homes[0].Outside})
	seen := ""
	for i := range 600 {
		c.town.now = c.clock.Tick()
		r := c.Submit(me, spatialProposal(c, fmt.Sprint("look-", i), ActionWildlife, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if w := c.town.Entities[me].Watch; w != nil {
			seen = w.Kind
			break
		}
	}
	if seen == "" {
		t.Fatal("no wildlife seen in ten hours")
	}
	b = c.town
	floor := b.Entities[me].Placement.Cell.FloorID
	steps := []string{}
	for i := range 2 {
		c.town.now = c.clock.Tick()
		r := c.Submit(me, spatialProposal(c, fmt.Sprint("follow-", i), ActionWildlife, ActionArgs{}))
		steps = append(steps, r.Message)
		if c.town.Entities[me].Watch == nil {
			break
		}
	}
	t.Log(seen, steps)
	last := steps[len(steps)-1]
	haunt := c.town.wildHaunt(floor, seen)
	switch {
	case strings.Contains(last, "is gone") && strings.Contains(last, haunt):
		if !c.town.Entities[me].knowsHaunt(floor, seen) {
			t.Fatal("saw it go, and doesn't know where it lives")
		}
	case strings.Contains(last, "look away"):
		// Lost sight of it: no haunt learned.
	default:
		t.Fatal("a watch with no ending:", steps)
	}
	if strings.Contains(strings.Join(steps, " "), "{") {
		t.Fatal("unfilled words:", steps)
	}
	if !restores(t, c.town, c) {
		t.Fatal("not saved")
	}
}

// Seen go, an animal's haunt is told on the next sighting there.
func TestAKnownHaunt(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownTown, 0, -1, nil).town
	me := b.playerID()
	floor := b.Entities[me].Placement.Cell.FloorID
	for _, kind := range []string{"sparrow", "squirrel", "fox", "pigeon"} {
		if h := b.wildHaunt(floor, kind); h == "" || h == strings.ReplaceAll("wild_haunt_"+kind, "_", " ") {
			t.Fatal("no haunt words for", kind)
		}
	}
	e := b.Entities[me]
	e.Watch = &WildWatch{Kind: "fox", Floor: floor, Step: 1, At: b.now}
	b.Entities[me] = e
	for i := range 40 {
		b.now += int64(i)
		w := *b.Entities[me].Watch
		x := b.Entities[me]
		effect := b.followWatch(me, &x, w)
		if strings.Contains(effect.message, "is gone") {
			if !x.knowsHaunt(floor, "fox") || effect.payload.Address == "" {
				t.Fatal("a going with no haunt learned")
			}
			return
		}
	}
	t.Fatal("never saw the fox go")
}

// Heard before seen: listening out of doors catches an animal without
// naming it; looking soon after goes after the sound and finds it, and the
// watch goes on from there. A kind with no sounds is never heard.
func TestHeardBeforeSeen(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownTown, 0, -1, nil)
	b := c.town
	me := b.playerID()
	withTraits(b, me, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.Careful, e.Curious = false, 0, maxStat, maxStat })
	moveTo(b, me, Placement{Cell: b.Homes[0].Outside})
	heard := ""
	for i := range 600 {
		c.town.now = c.clock.Tick()
		r := c.Submit(me, spatialProposal(c, fmt.Sprint("listen-", i), ActionListen, ActionArgs{}))
		if r.Status != "accepted" {
			t.Fatal(r)
		}
		if h := c.town.Entities[me].Heard; h != nil {
			heard = h.Kind
			if strings.Contains(r.Message, heard) {
				t.Fatal("a sound names its animal:", r.Message)
			}
			break
		}
	}
	if heard == "" {
		t.Fatal("nothing heard in ten hours of listening")
	}
	found := false
	for i := range 5 { // Going after it, a few times if it keeps out of sight.
		c.town.now = c.clock.Tick()
		r := c.Submit(me, spatialProposal(c, fmt.Sprint("after-", i), ActionWildlife, ActionArgs{}))
		if strings.Contains(r.Message, "follow the sound") {
			if !strings.Contains(r.Message, heard) || c.town.Entities[me].Watch == nil {
				t.Fatal("tracked down the wrong thing:", r.Message)
			}
			found = true
			break
		}
		if c.town.Entities[me].Heard == nil {
			break // Looked, and lost it: the sound is spent.
		}
	}
	if !found {
		t.Fatal("went after the", heard, "and never found it")
	}
	if !restores(t, c.town, c) {
		t.Fatal("not saved")
	}
	b = c.town
	saved := b.Phrases[wordListPrefix+"wild_sound_"+heard]
	b.Phrases[wordListPrefix+"wild_sound_"+heard] = ""
	if len(b.wildSounds(heard)) != 0 {
		t.Fatal("a silent kind has sounds")
	}
	b.Phrases[wordListPrefix+"wild_sound_"+heard] = saved
}
