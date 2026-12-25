// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// The one who takes the round goes out onto the street and walks to the
// door of each letter, in the order they're due, and a letter is in its box
// at its own minute of the round (post_walk.go).
func TestThePostieWalksTheRound(t *testing.T) {
	t.Parallel()
	for seed := int64(1); seed < 40; seed++ {
		c := townWith(t, seed, TownLarge, 0, -1, nil)
		b := c.town
		po := b.postOffice()
		if po == nil {
			continue
		}
		var round postRound
		var set int64
		for d := int64(2); d < 6 && set == 0; d++ {
			for _, r := range b.postRoundsOn(po, d) {
				if r.carrier != "" && r.carrier != b.playerID() {
					round, set = r, tickOf(d, r.minute)
					break
				}
			}
		}
		if set == 0 {
			continue
		}
		var to []string
		for _, id := range b.sortedActors() {
			if id != b.playerID() && id != round.carrier && !worksAt(po, id) && b.homeAddress(id) != "" && len(to) < 2 {
				to = append(to, id)
			}
		}
		for i, id := range to {
			l := letter{Post: uint64(1<<40 + i), From: b.playerID(), To: id, Address: b.homeAddress(id), Body: "Hello.", Tick: set - 60}
			if got, want := b.letterArrives(l), set+b.stopMinute(l.Address); got != want {
				t.Fatal(seed, "the letter isn't due at its door's minute", got, want)
			}
			b.Letters = append(b.Letters, l)
		}
		if b.homeOf(to[0]) == b.homeOf(to[1]) {
			continue
		}
		first, second := to[0], to[1]
		if b.letterArrives(b.Letters[len(b.Letters)-1]) < b.letterArrives(b.Letters[len(b.Letters)-2]) {
			first, second = second, first
		}
		if at, ok := b.nextDoor(set, set); !ok || at != b.homeOf(first).Outside {
			t.Fatal(seed, "the round's first door isn't the letter due first")
		}
		if _, _, ok := b.roundUnderway(round.carrier, set-1); ok {
			t.Fatal(seed, "the round under way before it sets out")
		}
		// Walk it, step by step, from the post office.
		b.now = set
		moveTo(b, round.carrier, Placement{Cell: po.Entry})
		withTraits(b, round.carrier, func(e *SpatialEntity) { e.Asleep, e.WakeAt, e.BusyUntil = false, 0, 0 })
		act := func(p Proposal) spatialEffect {
			p.Scope = Scope{"town", "main"}
			e, failure := b.resolveSpatial(round.carrier, p)
			if failure != nil {
				t.Fatal(seed, "a step failed:", failure.code)
			}
			return e
		}
		left, reached := false, map[string]bool{}
		for steps := 0; steps < 400; steps++ {
			e := b.Entities[round.carrier]
			effect, ok := b.postieTurn(round.carrier, e, b.now, act)
			if !ok {
				break // The bag's empty.
			}
			if effect.kind != "" {
				b.Entities[round.carrier] = effect.entity
			}
			at := b.Entities[round.carrier].Placement.Cell
			if b.businessAt(at) == nil && b.homeAt(at) == nil {
				left = true
			}
			for _, id := range to {
				if at == b.homeOf(id).Outside {
					reached[id] = true
					if id == second && !reached[first] {
						t.Fatal(seed, "the second door before the first")
					}
					for i := range b.Letters {
						if b.Letters[i].To == id && b.Letters[i].Post >= 1<<40 {
							b.Letters[i].Delivered = true // In its box: on to the next.
						}
					}
				}
			}
		}
		if !left || !reached[first] || !reached[second] {
			t.Fatal(seed, "the round wasn't walked: out", left, "doors", reached)
		}
		if _, ok := b.nextDoor(set, b.now); ok {
			t.Fatal(seed, "a door left with the bag empty")
		}
		return
	}
	t.Skip("no large town with a post office and a round")
}
