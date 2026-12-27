// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// The walking level (docs/plans/stats.md; owner, 27 December 2026): how far
// someone walks before their legs tire, a hidden level from 1 to 10 for every
// character, the player and townsfolk alike. It starts from the seed, a bit
// higher for the strong; from there strength has no say. Walking until tired,
// over at least four squares, and then resting is a session of practice, by
// the rule every stat grows by (strength.go), so whoever walks a lot walks
// farther. It takes the place of the two trained bouts of endurance.go, which
// a save from before it keeps.
const (
	maxWalking    = 10
	middleWalking = 5
	middleStrides = 12 // Steps to a level of tiredness at the middling walking level: about an hour's walk tires them.
	strongStrides = 20 // At the top level.
	startsWalking = 3  // The least anyone starts at, and
	walkingSpread = 5  // over how many levels the seed spreads them.
)

// startingWalking is a new character's level: the seed's, and up to two more
// for the strong.
func (b *Town) startingWalking(id string, strength int) int {
	return startsWalking + int(seededSample(b.Seed, "walking/"+id, 0)%walkingSpread) + max(0, modifier(strength))
}

// giveWalking sets everyone's starting level in a new town, once they have
// their strength.
func (b *Town) giveWalking() {
	for id, e := range b.Entities {
		if e.Kind == Actor {
			e.Walking = b.startingWalking(id, e.Strength)
			if id == b.playerID() && !b.seedsPlayerStats() {
				e.Walking = startingCoordination(b.Difficulty) // The same start as their other stats.
			}
			b.Entities[id] = e
		}
	}
}

// stridesOf is how many steps raise this person's tiredness by a level.
func (b *Town) stridesOf(e SpatialEntity) int {
	usual := b.stridesPerLevel()
	if e.Walking == 0 || usual == 1 {
		return usual
	}
	if e.Walking <= middleWalking {
		return middleStrides - middleWalking + e.Walking
	}
	return middleStrides + (e.Walking-middleWalking)*(strongStrides-middleStrides)/(maxWalking-middleWalking)
}

// fitness is what being used to walking adds to running and hiking, 0 to 2.
func (e SpatialEntity) fitness() int {
	if e.Walking > 0 {
		return max(0, modifier(e.Walking))
	}
	return e.EnduranceBouts
}

// restLegs settles the walk since the last rest, as someone rests, and
// reports whether it was practice.
func (b *Town) restLegs(e *SpatialEntity) bool {
	walked := e.recoverEndurance()
	if walked && e.Walking > 0 {
		b.practiseAbility(&e.Walking, &e.WalkingPractice, &e.WalkingTick, maxWalking, b.now)
	}
	return walked
}

// WalkingOf is a character's walking level, for developer tools.
func (b *Town) WalkingOf(id string) int { return b.Entities[id].Walking }

func (b *Town) validWalking(id string, e SpatialEntity) error {
	if e.Walking == 0 && e.WalkingPractice == 0 && e.WalkingTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.Walking < 1 || e.Walking > maxWalking || e.WalkingPractice < 0 || e.WalkingPractice >= b.abilitySessions(e.Walking) ||
		e.WalkingTick < 0 || e.WalkingTick != 0 && !b.MinuteClock || e.EnduranceBouts != 0 {
		return fmt.Errorf("invalid walking level for %q", id)
	}
	return nil
}
