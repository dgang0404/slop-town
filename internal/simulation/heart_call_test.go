// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"testing"
)

// Someone drawn to a person goes after them only if that person could be
// asked: not while a no still stands, not someone taken, and not someone
// they could never fancy.
func TestWhomSomeoneGoesToSee(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	id := firstUnattached(b)
	var z string
	for _, other := range b.sortedActors() {
		if other != id && other != b.playerID() && b.courtshipFree(other) && !b.related(id, other) && b.homeOf(other) != nil && b.homeOf(other) != b.homeOf(id) {
			z = other
			break
		}
	}
	if z == "" {
		t.Skip("nobody here to be drawn to")
	}
	withTraits(b, id, func(e *SpatialEntity) {
		e.Attraction, e.DrawnTo, e.Affection, e.Bonds = "any", map[string]int{z: 3}, map[string]int{z: likedLevel}, nil
		e.Goal, e.GoalMet = goalLove, 0
	})
	withTraits(b, z, func(e *SpatialEntity) { e.Attraction, e.Bonds = "any", nil })
	evenings := func() int {
		n := 0
		for day := int64(1); day <= 200; day++ {
			switch b.heartToSee(id, day) {
			case z:
				n++
			case "":
			default:
				t.Fatal("went after somebody they aren't drawn to")
			}
		}
		return n
	}
	if n := evenings(); n < 40 || n > 160 {
		t.Fatal("evenings of 200 they go:", n)
	}
	b.changeBond(id, z, func(r *Bond) { r.RefusedUntil = 200 })
	if n := evenings(); n != 0 {
		t.Fatal("went after someone who had said no:", n)
	}
	b.changeBond(id, z, func(r *Bond) { r.RefusedUntil = 0 })
	withTraits(b, z, func(e *SpatialEntity) { e.Partner = "someone" })
	if n := evenings(); n != 0 {
		t.Fatal("went after someone taken:", n)
	}
	withTraits(b, z, func(e *SpatialEntity) { e.Partner = "" })
	withTraits(b, id, func(e *SpatialEntity) { e.Attraction = "none" })
	if n := evenings(); n != 0 {
		t.Fatal("went after someone they couldn't fancy:", n)
	}
}

// Played over some evenings, townsfolk set off, some find the one they're
// looking for, and the town saves and restores while they're on their way.
func TestAnEveningToSeeThem(t *testing.T) {
	t.Parallel()
	set, restored, asked := 0, false, 0
	for seed := int64(1); seed <= 4 && asked == 0; seed++ {
		c := townWith(t, seed, TownTown, 0, -1, nil)
		for _, id := range c.town.sortedActors() { // Everyone free is drawn to everyone free.
			if id == player || !c.town.courtshipFree(id) {
				continue
			}
			withTraits(c.town, id, func(e *SpatialEntity) {
				e.Attraction, e.DrawnTo, e.Affection, e.AffectionFade = "any", map[string]int{}, map[string]int{}, map[string]int{}
				for _, z := range c.town.sortedActors() {
					if z != id && z != player && c.town.courtshipFree(z) && !c.town.related(id, z) {
						e.DrawnTo[z], e.Affection[z], e.AffectionFade[z] = 3, likedLevel, c.town.affectionStepOf(id)
					}
				}
			})
		}
		looking := map[string]string{}
		seen := len(c.History())
		for minute := range 2 * minutesPerDay {
			if asked > 0 {
				break // Seen: somebody set off, found them and asked.
			}
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("e-", minute), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(seed, minute, r)
			}
			history := c.History()
			for _, e := range history[seen:] {
				if x := e.Payload.Dialogue.Statement; x.Intent == "bond" && x.Topic == "casual" && looking[e.ActorID] == e.Payload.Target && e.Payload.Target != "" {
					asked++
				}
			}
			seen = len(history)
			for _, id := range c.town.sortedActors() {
				who := c.town.Entities[id].HeartFor
				if who != "" && looking[id] == "" {
					set++
					if !restored {
						restores(t, c.town, c)
						restored = true
					}
				}
				looking[id] = who
			}
		}
		if err := c.town.Validate(); err != nil {
			t.Fatal(seed, err)
		}
	}
	if set == 0 || !restored || asked == 0 {
		t.Fatal("set off", set, "asked on finding them", asked)
	}
	t.Log("set off", set, "asked on finding them", asked)
}
