// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "maps"

// Fading (owner request, 30 November 2026). Affection and trust drift back
// toward nothing when nothing renews them. Each one-way level has its own
// timer. Any change to the level, up or down, starts it again, and when it
// runs out the level moves a step toward zero. Distrust fades the same way as
// trust, so a lie is slowly forgiven if nothing else goes wrong. Trust fades
// a step a day and liking half a day; in a sized town each person's steps
// last a seeded four to eight days, for liking and for trust apart. The
// rates are placeholders to tune.

// affectionStep is how long a step of affection lasts: half a day on town time.
func (b *Town) affectionStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 12 * 60
	}
	return 12
}

// affectionStepOf is how long a step of this person's liking lasts. In a
// sized town, a seeded four to eight days each (story pulls, the owner's
// decisions of 12 December 2026: a friendship should hold between visits,
// and between meetings every few days; one to two days was too short);
// elsewhere, as before. Never shorter than affectionStep, so timers set by
// the old rule stay good.
func (b *Town) affectionStepOf(id string) int {
	step := b.affectionStep()
	if !b.sized() || step != 12*60 {
		return step
	}
	return likingFadeMin + int(seededSample(b.Seed, "fade/liking/"+id, 0)%uint64(likingFadeMax-likingFadeMin+1))
}

const likingFadeMin, likingFadeMax = 4 * 24 * 60, 8 * 24 * 60 // Minutes a step of liking lasts in a sized town.

// trustStep is how long a step of trust or distrust lasts: a day on town time.
func (b *Town) trustStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 24 * 60
	}
	return 24
}

// trustStepOf is how long a step of this person's trust or distrust lasts.
// In a sized town, a seeded four to eight days each (the owner's decision of
// 13 December 2026: at a step a day, trust ebbed away between the times a
// word could check out, and only families kept any); elsewhere, as before.
// Never shorter than trustStep, so timers set by the old rule stay good.
func (b *Town) trustStepOf(id string) int {
	step := b.trustStep()
	if !b.sized() || step != 24*60 {
		return step
	}
	return trustFadeMin + int(seededSample(b.Seed, "fade/trust/"+id, 0)%uint64(trustFadeMax-trustFadeMin+1))
}

const trustFadeMin, trustFadeMax = 4 * 24 * 60, 8 * 24 * 60 // Minutes a step of trust lasts in a sized town.

// renewed returns a copy of timers with toward's timer started again, or
// cleared if the level is gone. Before fadeVersion there are no timers.
func (b *Town) renewed(timers, levels map[string]int, toward string, step int) map[string]int {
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
func (b *Town) fadeRelationships() {
	if b.ContentVersion < fadeVersion {
		return
	}
	for id, e := range b.Entities {
		if e.AffectionFade == nil && e.TrustFade == nil {
			continue
		}
		e.Affection, e.AffectionFade = fadeLevels(e.Affection, e.AffectionFade, b.affectionStepOf(id))
		e.Trust, e.TrustFade = fadeLevels(e.Trust, e.TrustFade, b.trustStepOf(id))
		b.Entities[id] = e
	}
	b.keepFamilyBonds()
}

// validFade checks that every level has a running timer and every timer a level.
func (b *Town) validFade(id string, e SpatialEntity) bool {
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
	return check(e.Affection, e.AffectionFade, b.affectionStepOf(id)) && check(e.Trust, e.TrustFade, b.trustStepOf(id))
}
