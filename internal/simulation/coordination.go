// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Coordination (docs/plans/stats.md, the owner's decisions of 30 November
// 2026). The fourth stat, a hidden level from 1 to 10 for every character,
// the same for residents and the player. It is how deft someone's hands are:
//   - Discreet moves. A discreet take is harder to spot for a deft hand and
//     easier for a clumsy one: each level above or below the middle (5) moves
//     the taker's stealth two points out of a hundred.
//   - Careful handling. From coordination 7, someone sets down a thing that
//     would clatter, such as the wooden spoon, without a sound.
//
// It grows with fine work: a discreet take, or harvesting a sprig, is a
// session of practice, at most one an hour on town time, by the rule the
// other stats use. Avoiding a blow waits for fights.
const (
	coordinationVersion = 68
	maxCoordination     = 10
	middleCoordination  = 5
	deftLevel           = 7 // From here, a clattering thing goes down quietly.
	stealthPerLevel     = 2
)

// startingCoordination is where the player starts on each level.
func startingCoordination(difficulty string) int {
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

// giveCoordination sets everyone's starting coordination in a new town.
func (b *Bakery) giveCoordination() {
	if b.ContentVersion < coordinationVersion {
		return
	}
	prefix := url.PathEscape(b.WorldID) + "/"
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		switch id {
		case b.playerID():
			e.Coordination = startingCoordination(b.Difficulty)
		case prefix + "baker":
			e.Coordination = 4 + int(seededSample(b.Seed, "coordination/"+id, 0)%5) // Shaping dough takes deft hands: 4 to 8.
		default:
			e.Coordination = 2 + int(seededSample(b.Seed, "coordination/"+id, 0)%7) // 2 to 8.
		}
		b.Entities[id] = e
	}
}

// stealthShift is how much a taker's coordination moves their stealth.
func (b *Bakery) stealthShift(e SpatialEntity) int {
	if b.ContentVersion < coordinationVersion || e.Coordination == 0 {
		return 0
	}
	return stealthPerLevel * (e.Coordination - middleCoordination)
}

// setsDownQuietly reports whether someone puts a thing down without its clatter.
func (b *Bakery) setsDownQuietly(e SpatialEntity, item SpatialEntity) bool {
	return b.ContentVersion >= coordinationVersion && e.Coordination >= deftLevel && item.DropSound != ""
}

// fineWork counts a discreet take or a harvest as practice.
func (b *Bakery) fineWork(actorID string, tick int64) {
	if b.ContentVersion < coordinationVersion {
		return
	}
	e := b.Entities[actorID]
	b.practice(&e.Coordination, &e.CoordinationPractice, &e.CoordinationTick, maxCoordination, tick)
	b.Entities[actorID] = e
}

// CoordinationOf is a character's coordination, for developer tools.
func (b *Bakery) CoordinationOf(id string) int { return b.Entities[id].Coordination }

func (b *Bakery) validCoordination(id string, e SpatialEntity) error {
	if e.Coordination == 0 && e.CoordinationPractice == 0 && e.CoordinationTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.Coordination < 1 || e.Coordination > maxCoordination || e.CoordinationPractice < 0 || e.CoordinationPractice >= b.sessionsFor(e.Coordination) ||
		e.CoordinationTick < 0 || (e.CoordinationTick != 0 && !b.MinuteClock) {
		return fmt.Errorf("invalid coordination for %q", id)
	}
	return nil
}
