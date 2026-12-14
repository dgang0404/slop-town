// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Perception (docs/plans/stats.md, the owner's decisions of 30 November 2026).
// The fifth stat, a hidden level from 1 to 10 for every character, the same
// for residents and the player. It replaces the seeded perception aptitude
// (0 to 20) that witnesses and listeners used before, as one number that grows:
//   - Noticing. Witnesses of a discreet take score twice their perception,
//     where they used their aptitude.
//   - Hearing farther. From perception 7, sounds carry a square farther to
//     them, where an aptitude of 14 did before.
//   - Seeing who's hiding. From perception 8, someone crouching behind cover
//     close by (within two squares, the cover between) is seen.
//
// Residents start from their old aptitude, halved, so they notice what they
// did; the player's comes from the difficulty. It grows by looking and
// listening closely: listening or examining something is a session of
// practice, at most one an hour on town time, by the rule the other stats use.
const (
	perceptionVersion = 69
	maxPerception     = 10
	keenEarsLevel     = 7 // From here, sounds carry a square farther.
	sharpEyesLevel    = 8 // From here, someone hiding close by is seen.
	sharpEyesReach    = 2 // Squares: cover between you and someone right behind it.
)

// startingPerception is where the player starts on each level.
func startingPerception(difficulty string) int {
	switch LevelName(difficulty) {
	case Easy:
		return 6
	case Hard:
		return 4
	case SuperHard, SuperDuperHard, SuperDuperDuperHard, SuperDuperDuperDuperHard:
		return 3
	}
	return 5
}

// givePerception sets everyone's starting perception in a new town.
func (b *Town) givePerception() {
	if b.ContentVersion < perceptionVersion {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		e.Perception = min(max(perceptionAptitude(b.Seed, id)/2, 1), maxPerception)
		if id == b.playerID() && !b.seedsPlayerStats() {
			e.Perception = startingPerception(b.Difficulty)
		} else if b.experiencedAt(id, "perception") {
			e.Perception = min(maxPerception, e.Perception+1)
		}
		e.Perception = b.leanStat(id, "perception", e.Perception) // Other careers, from the seed (career_lean.go).
		b.Entities[id] = e
	}
}

// noticing is how sharp someone's senses are, out of 20: twice their
// perception, or their seeded aptitude before perceptionVersion.
func (b *Town) noticing(id string) int {
	if e := b.Entities[id]; b.ContentVersion >= perceptionVersion && e.Perception > 0 {
		return max(2*(e.Perception+b.guard(id))-b.dulled(id), 1) // Groggy or exhausted, duller (sleep_length.go).
	}
	return perceptionAptitude(b.Seed, id)
}

// spotsHidden reports whether an observer at one cell sees past the cover of
// someone crouching at another.
func (b *Town) spotsHidden(observer string, at, hidden CellPosition) bool {
	return b.ContentVersion >= perceptionVersion && b.Entities[observer].Perception+b.guard(observer) >= sharpEyesLevel &&
		at.FloorID == hidden.FloorID && manhattanDistance(at, hidden) <= sharpEyesReach
}

// lookClosely counts listening or examining as practice.
func (b *Town) lookClosely(e *SpatialEntity, tick int64) {
	if b.ContentVersion >= perceptionVersion {
		b.practice(&e.Perception, &e.PerceptionPractice, &e.PerceptionTick, maxPerception, tick)
	}
}

// PerceptionOf is a character's perception, for developer tools.
func (b *Town) PerceptionOf(id string) int { return b.Entities[id].Perception }

func (b *Town) validPerception(id string, e SpatialEntity) error {
	if e.Perception == 0 && e.PerceptionPractice == 0 && e.PerceptionTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.Perception < 1 || e.Perception > maxPerception || e.PerceptionPractice < 0 || e.PerceptionPractice >= b.sessionsFor(e.Perception) ||
		e.PerceptionTick < 0 || (e.PerceptionTick != 0 && !b.MinuteClock) {
		return fmt.Errorf("invalid perception for %q", id)
	}
	return nil
}
