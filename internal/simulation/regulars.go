// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Regulars (the owner's decision, 12 December 2026). Townsfolk who keep
// turning up at the same place, at the same time, the workplace in the morning,
// a hobby spot in the evening, the same stretch of street on the way to work,
// come to know each other's faces. Once they've shared a place on enough
// different days, a seeded two to four for each pair, they're regulars:
//   - they know each other well enough to chat without an introduction
//     (small_talk.go), as neighbours and colleagues do;
//   - and a friendly talk with a regular warms a little more readily
//     (chat_warmth.go): a familiar face.
//
// Townsfolk otherwise came to know few people beyond the ones they live and
// work with, so nobody outside their home liked or trusted them.
const (
	regularEvery    = 15 // Minutes between looks around.
	regularReach    = 3  // Within a short chat's reach, as small talk is.
	regularAfterMin = 2  // Days sharing a place before they're regulars.
	regularAfterMax = 4
)

// Seeded: each draws its own (seeded_number.go).
var (
	regularWarm = seededNumber{"regular warm", 5, 15} // In a hundred, added to a regular's readiness to warm.
)

// noticeRegulars has each townsperson out and about note who shares their
// place this minute, once a day each. It returns, for each face seen, who
// saw it and knows them by name (faces_met.go).
func (b *Town) noticeRegulars(scope Scope, tick int64) map[string][]string {
	if tick%regularEvery != 0 {
		return nil
	}
	faces := map[string][]string{}
	day := townDay(tick)
	byPlace := map[string][]string{}
	for _, id := range b.sortedActors() {
		e := b.Entities[id]
		if !e.aware() || e.Dead || e.HeldUntil != 0 || b.homeAt(e.Placement.Cell) != nil {
			continue
		}
		byPlace[e.Placement.Cell.FloorID] = append(byPlace[e.Placement.Cell.FloorID], id)
	}
	for _, floor := range slices.Sorted(maps.Keys(byPlace)) {
		here := byPlace[floor]
		for i, id := range here {
			e := b.Entities[id]
			if len(here) < 2 {
				continue
			}
			var view sight
			var seen []string
			for j, other := range here {
				if i == j || e.SeenLast[other] >= day || !b.soundReaches(e.Placement.Cell, b.Entities[other].Placement.Cell, regularReach) {
					continue
				}
				if view.b == nil { // Look only once there is a new face to look for.
					var err error
					if view, err = b.sightOf(scope, id); err != nil {
						break
					}
				}
				if view.hasTarget(other) {
					seen = append(seen, other)
				}
			}
			if len(seen) == 0 {
				continue
			}
			for _, other := range seen {
				if b.knowsForTalk(id, other) {
					faces[other] = append(faces[other], id)
				}
			}
			days, last := maps.Clone(e.SeenDays), maps.Clone(e.SeenLast) // Replaced, not changed.
			if days == nil {
				days, last = map[string]int{}, map[string]int64{}
			}
			for _, other := range seen {
				days[other]++
				last[other] = day
			}
			e.SeenDays, e.SeenLast = days, last
			b.Entities[id] = e
			for _, other := range seen {
				b.meetAgain(id, other, day)
				b.growClose(id, other, day) // courtship.go
			}
		}
	}
	return faces
}

// regulars reports whether these two have shared a place on enough days to
// know each other's faces. Each has to have seen the other.
func (b *Town) regulars(id, other string) bool {
	need := b.regularAfter(id, other)
	return b.Entities[id].SeenDays[other] >= need && b.Entities[other].SeenDays[id] >= need
}

func (b *Town) regularAfter(id, other string) int {
	a, z := min(id, other), max(id, other)
	return regularAfterMin + int(seededSample(b.Seed, "regulars/"+a+"/"+z, 0)%(regularAfterMax-regularAfterMin+1))
}

// validRegulars checks the marks: only people can see and be seen.
func (b *Town) validRegulars(id string, e SpatialEntity) error {
	if len(e.SeenDays) == 0 && len(e.SeenLast) == 0 {
		return nil
	}
	if e.Kind != Actor || len(e.SeenDays) != len(e.SeenLast) {
		return fmt.Errorf("invalid regulars for %q", id)
	}
	for other, n := range e.SeenDays {
		if other == id || b.Entities[other].Kind != Actor || n < 1 || e.SeenLast[other] < 1 {
			return fmt.Errorf("invalid regulars for %q", id)
		}
	}
	return nil
}
