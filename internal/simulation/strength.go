// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Strength (docs/plans/stats.md, the owner's decisions of 30 November 2026).
// It is the first of the stats, a hidden level from 1 to 10 for every
// character, and the same for residents and the player:
//   - Everything has weight. An item's weight is its own level from 1 to 10
//     (1 unless set). Nobody can lift anything heavier than their strength,
//     or carry more in all than their strength, so strength opens actions.
//   - Work draws on it. The baker and the porter start strong; the others'
//     comes from the seed, and the player's from the difficulty.
//   - It grows with practice, as endurance does: kneading dough, or lifting
//     something heavy for you, is a session of practice, at most one an hour
//     on town time. Enough sessions raise it a level. Nothing announces it.
//
// Its first heavy thing is its stock in the crate: a sack of flour at a workplace.
const (
	maxStrength          = 10
	strengthPracticeGap  = 60 // Minutes between sessions on town time.
	heavyForYouWithin    = 1  // Lifting something this close to your strength is practice.
	lightestTrainingLift = 3
)

// startingStrength is where the player starts on each level.
func startingStrength(difficulty string) int {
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

// giveStrength sets everyone's starting strength and stocks the crate with
// something heavy, in a new town.
func (b *Town) giveStrength() {
	prefix := url.PathEscape(b.WorldID) + "/"
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		switch {
		case id == b.playerID() && !b.seedsPlayerStats():
			e.Strength = startingStrength(b.Difficulty)
		case b.experiencedAt(id, "strength"):
			e.Strength = 5 + int(seededSample(b.Seed, "strength/"+id, 0)%4) // Their work keeps them strong: 5 to 8.
		default:
			e.Strength = 2 + int(seededSample(b.Seed, "strength/"+id, 0)%6) // 2 to 7.
		}
		e.Strength = b.leanStat(id, "strength", e.Strength) // Other careers, from the seed (career_lean.go).
		b.Entities[id] = e
	}
	if b.Entities[b.supplyHolderID()].Kind == Container {
		b.Entities[prefix+"stock"] = SpatialEntity{Name: b.Stock.Name, Kind: Item, Portable: true, Weight: b.stockWeight(),
			Placement: Placement{HolderID: b.supplyHolderID()}}
	}
}

// weightOf is how heavy an item is, once weight counts: its own set weight,
// or what follows from its size and material (materials.go).
func (b *Town) weightOf(id string, e SpatialEntity) int {
	if e.Kind != Item {
		return 0
	}
	if e.Weight > 0 {
		return e.Weight
	}
	return max(b.thingWeight(id, e), 1)
}

// load is the weight of everything someone carries.
func (b *Town) load(id string) int {
	total := 0
	for item, e := range b.Entities {
		if e.Placement.HolderID == id {
			total += b.weightOf(item, e)
		}
	}
	return total
}

// canCarry reports why someone can't take on an item, if they can't. Who
// doesn't yet have a strength carries anything, as before.
func (b *Town) canCarry(id string, item SpatialEntity, you bool) *actionFailure {
	return b.canCarryThing(id, "", item, you)
}

// canCarryThing is canCarry for a thing that's in the world: which one it is
// settles its material, and so its weight.
func (b *Town) canCarryThing(id, itemID string, item SpatialEntity, you bool) *actionFailure {
	person := b.Entities[id]
	if person.Strength == 0 {
		return nil
	}
	weight := b.weightOf(itemID, item)
	person.Strength = b.strengthNow(person) // Weaker while hungry (hunger.go).
	subject, has := "You", "you"
	if !you {
		subject, has = b.theWhoCap(person.Name), "they"
	}
	if weight > person.Strength {
		if you {
			return b.namedActionFail("too_heavy", "fail-too-heavy-you", "The "+item.Name+" is too heavy for you to lift.", map[string]string{"name": item.Name})
		}
		return b.namedActionFail("too_heavy", "fail-too-heavy-other", "The "+item.Name+" is too heavy for "+b.theWho(person.Name)+" to take.", map[string]string{"name": item.Name, "person": person.Name})
	}
	if b.load(id)+weight > person.Strength {
		return b.namedActionFail("hands_full", "fail-hands-full", subject+" can't carry the "+item.Name+" as well as everything "+has+" have.", map[string]string{"subject": subject, "name": item.Name, "pronoun": has})
	}
	return nil
}

// practiseStrength counts a session of practice and reports whether it raised
// the level. On town time, sessions less than an hour apart count once.
func (b *Town) practiseStrength(e *SpatialEntity, tick int64) bool {
	if b.hungryLabour(*e) {
		return false // Hungry labour trains nothing (practice_counts.go).
	}
	return b.practiseAbility(&e.Strength, &e.StrengthPractice, &e.StrengthTick, maxStrength, tick)
}

// tuningVersion (72): the first tuning pass (docs/plans/stats.md). Each level
// takes as many sessions of practice as the level itself, so a stat at 5 needs
// five to reach 6 and one at 9 needs nine to reach 10. Before it, every level
// took strengthSessions.
const tuningVersion = 72

// sessionsFor is how many sessions of practice raise a stat from this level.
func (b *Town) sessionsFor(level int) int {
	return max(level, 2)
}

// averageAbility is about the middle of an ability. Anyone below it learns it
// twice as fast, until they're there (docs/plans/stats.md, "A fair start";
// owner, 27 December 2026), so a low one is somewhere to grow.
const averageAbility = 5

// abilitySessions is sessionsFor one of the abilities everyone has.
func (b *Town) abilitySessions(level int) int {
	if level < averageAbility {
		return (level + 1) / 2
	}
	return b.sessionsFor(level)
}

// practiseAbility is practice for one of the abilities everyone has.
func (b *Town) practiseAbility(level, sessions *int, last *int64, top int, tick int64) bool {
	return b.practiseFor(b.abilitySessions(*level), level, sessions, last, top, tick)
}

// practice counts a session toward a stat's next level and reports whether it
// rose. Every stat grows this way. On town time, sessions less than an hour
// apart count once. Someone without the stat doesn't practise it.
func (b *Town) practice(level, sessions *int, last *int64, top int, tick int64) bool {
	return b.practiseFor(b.sessionsFor(*level), level, sessions, last, top, tick)
}

func (b *Town) practiseFor(needed int, level, sessions *int, last *int64, top int, tick int64) bool {
	if *level == 0 || *level >= top {
		return false
	}
	if b.MinuteClock {
		if *last != 0 && tick-*last < strengthPracticeGap {
			return false
		}
		*last = max(tick, 1)
	}
	if *sessions++; *sessions < needed {
		return false
	}
	*level++
	*sessions = 0
	return true
}

// haul lets lifting something heavy for you count as practice.
func (b *Town) haul(actorID, itemID string, tick int64) {
	actor := b.Entities[actorID]
	weight := b.weightOf(itemID, b.Entities[itemID])
	if weight < lightestTrainingLift || weight < actor.Strength-heavyForYouWithin {
		return
	}
	b.practiseStrength(&actor, tick)
	b.Entities[actorID] = actor
}

// StrengthOf is a character's strength, for developer tools.
func (b *Town) StrengthOf(id string) int { return b.Entities[id].Strength }

func (b *Town) validStrength(id string, e SpatialEntity) error {
	if e.Weight != 0 && (e.Kind != Item || e.Weight < 1 || e.Weight > maxStrength) {
		return fmt.Errorf("invalid weight for %q", id)
	}
	if e.Strength == 0 && e.StrengthPractice == 0 && e.StrengthTick == 0 {
		return nil
	}
	if e.Kind != Actor || e.Strength < 1 || e.Strength > maxStrength || e.StrengthPractice < 0 || e.StrengthPractice >= b.abilitySessions(e.Strength) ||
		e.StrengthTick < 0 || (e.StrengthTick != 0 && !b.MinuteClock) {
		return fmt.Errorf("invalid strength for %q", id)
	}
	if b.load(id) > e.Strength {
		return fmt.Errorf("%q carries more than they can", id)
	}
	return nil
}
