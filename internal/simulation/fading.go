// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Fading (owner request, 30 November 2026). Affection and trust drift back
// toward nothing when nothing renews them. Each one-way level has its own
// timer. Any change to the level, up or down, starts it again, and when it
// runs out the level moves a step toward zero. Distrust fades the same way as
// trust, so a lie is slowly forgiven if nothing else goes wrong. Trust fades
// more slowly than affection. Both rates are placeholders to tune.

// affectionStep is how long a step of affection lasts: half a day on town time.
func (b *Bakery) affectionStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 12 * 60
	}
	return 12
}

// trustStep is how long a step of trust or distrust lasts: a day on town time.
func (b *Bakery) trustStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 24 * 60
	}
	return 24
}

// renewed returns a copy of timers with toward's timer started again, or
// cleared if the level is gone. Before fadeVersion there are no timers.
func (b *Bakery) renewed(timers, levels map[string]int, toward string, step int) map[string]int {
	if b.ContentVersion < fadeVersion {
		return nil
	}
	next := maps.Clone(timers)
	if next == nil {
		next = map[string]int{}
	}
	if levels[toward] == 0 {
		delete(next, toward)
	} else {
		next[toward] = step
	}
	if len(next) == 0 {
		return nil
	}
	return next
}

// fadeLevels runs every timer down a turn, and moves each level whose timer
// ran out a step toward zero. It returns new maps when anything changed.
func fadeLevels(levels, timers map[string]int, step int) (map[string]int, map[string]int) {
	if len(timers) == 0 {
		return levels, timers
	}
	levels, timers = maps.Clone(levels), maps.Clone(timers)
	for other := range timers {
		if timers[other]--; timers[other] > 0 {
			continue
		}
		if levels[other] > 0 {
			levels[other]--
		} else {
			levels[other]++
		}
		if levels[other] == 0 {
			delete(levels, other)
			delete(timers, other)
		} else {
			timers[other] = step
		}
	}
	if len(levels) == 0 {
		levels = nil
	}
	if len(timers) == 0 {
		timers = nil
	}
	return levels, timers
}

// fadeRelationships ages everyone's affection and trust by one turn.
func (b *Bakery) fadeRelationships() {
	if b.ContentVersion < fadeVersion {
		return
	}
	for id, e := range b.Entities {
		if e.AffectionFade == nil && e.TrustFade == nil {
			continue
		}
		e.Affection, e.AffectionFade = fadeLevels(e.Affection, e.AffectionFade, b.affectionStep())
		e.Trust, e.TrustFade = fadeLevels(e.Trust, e.TrustFade, b.trustStep())
		b.Entities[id] = e
	}
	b.keepFamilyBonds()
}

// validFade checks that every level has a running timer and every timer a level.
func (b *Bakery) validFade(e SpatialEntity) bool {
	check := func(levels, timers map[string]int, step int) bool {
		if timers == nil {
			return b.ContentVersion < fadeVersion || levels == nil
		}
		if b.ContentVersion < fadeVersion || len(timers) != len(levels) {
			return false
		}
		for other, left := range timers {
			if levels[other] == 0 || left < 1 || left > step {
				return false
			}
		}
		return true
	}
	return check(e.Affection, e.AffectionFade, b.affectionStep()) && check(e.Trust, e.TrustFade, b.trustStep())
}
