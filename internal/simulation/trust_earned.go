// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Trust earned by time and deeds (the owner's decision, 13 December 2026).
// A word that checks out was the only way to come to trust someone
// (trust.go), and outside families that almost never happened: friends
// rarely saw the same thing. Now trust also grows from:
//   - Time together. Out and about, two people who know each other and spend
//     a while within talking reach of each other come to trust each other.
//     How long it takes is each person's own: a seeded one to three hours in
//     a day, longer for the watchful and shorter for the warm. It counts once
//     a day for each pair, and only up to trusted: past that, only words
//     that check out and deeds count.
//   - Help given. Whoever is helped, by someone bringing what they asked for
//     or lending a hand at their work, trusts the helper a step more.
// Both hold for the player as for townsfolk: the player's time near people
// counts the same way, and so does help the player gives or gets.

const (
	togetherTrustMin, togetherTrustMax = 60, 180 // Minutes together in a day before a step of trust.
	togetherDone                       = -1      // Today's step is taken for this pair.
)

// Seeded: each draws its own (seeded_number.go).
var (
	togetherWatchful = seededNumber{"together watchful", 45, 75} // Minutes more for the watchful, and less for the warm.
)

// togetherNeed is how long id must spend with someone in a day to trust them
// a step more.
func (b *Town) togetherNeed(id string) int {
	need := togetherTrustMin + int(seededSample(b.Seed, "trust/together/"+id, 0)%uint64(togetherTrustMax-togetherTrustMin+1))
	return max(regularEvery, need+b.guard(id)*b.number(togetherWatchful))
}

// spendTimeTogether counts this sweep's minutes for everyone out and about
// near someone they know, and takes a step of trust where it's due.
func (b *Town) spendTimeTogether(tick int64) {
	if tick%regularEvery != 0 {
		return
	}
	day := townDay(tick)
	byPlace := map[string][]string{}
	people := []string{b.playerID()}
	for n := 1; n <= b.townsfolkCount(); n++ {
		people = append(people, b.TownsfolkID(n))
	}
	for _, id := range people {
		e := b.Entities[id]
		if e.Kind != Actor || !e.aware() || e.Dead || e.HeldUntil != 0 || b.homeAt(e.Placement.Cell) != nil {
			continue
		}
		byPlace[e.Placement.Cell.FloorID] = append(byPlace[e.Placement.Cell.FloorID], id)
	}
	for _, floor := range slices.Sorted(maps.Keys(byPlace)) {
		here := byPlace[floor]
		for _, id := range here {
			e := b.Entities[id]
			counts := e.Together
			if e.TogetherOn != day {
				counts = nil // A new day.
			}
			changed := false
			for _, other := range here {
				if other == id || counts[other] == togetherDone || !b.knowsForTalk(id, other) ||
					!b.soundReaches(e.Placement.Cell, b.Entities[other].Placement.Cell, regularReach) {
					continue
				}
				if !changed {
					counts, changed = maps.Clone(counts), true // Replaced, not changed.
					if counts == nil {
						counts = map[string]int{}
					}
				}
				counts[other] += regularEvery
				if counts[other] >= b.togetherNeed(id) {
					counts[other] = togetherDone
					if b.Entities[id].Trust[other] < trustedLevel {
						b.trustMore(id, other)
					}
				}
			}
			if changed {
				e = b.Entities[id] // trustMore may have changed them.
				e.Together, e.TogetherOn = counts, day
				b.Entities[id] = e
			}
		}
	}
}

// trustHelper has whoever was helped trust the helper a step more.
func (b *Town) trustHelper(event Event) {
	if doer, helped := b.goodTurn(event); doer != "" && helped != "" {
		b.trustMore(helped, doer)
		if helped != doer && (b.Entities[helped].Bonds[doer].Rank > 0 || b.isFamily(helped, doer) || b.related(helped, doer) || b.friendship(helped, doer) > notFriends) {
			b.changeBond(helped, doer, func(r *Bond) { r.Support++ })
		}
	}
}

// validTogether checks the day's counts: only people, in a sized town.
func (b *Town) validTogether(id string, e SpatialEntity) error {
	if len(e.Together) == 0 {
		return nil
	}
	if e.Kind != Actor || e.TogetherOn < 1 {
		return fmt.Errorf("invalid time together for %q", id)
	}
	for other, minutes := range e.Together {
		if other == id || b.Entities[other].Kind != Actor || minutes != togetherDone && (minutes < 1 || minutes > 24*60) {
			return fmt.Errorf("invalid time together for %q", id)
		}
	}
	return nil
}
