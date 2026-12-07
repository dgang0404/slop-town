// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"net/url"
)

// Personality traits (docs/plans/stats.md, owner decisions of 30 November
// 2026). The simulation uses the five-factor model under Slop Town's own
// names, each a hidden level from 1 to 10:
//   - Outgoing (extraversion) is the level first built as outgoing level.
//   - Curious (openness): set in their ways at the low end, curious at the high.
//   - Careful (conscientiousness): easygoing, or careful.
//   - Warm (agreeableness): prickly, or warm.
//   - Nerves (neuroticism): calm, or focused.
//
// Both ends of every trait are worth having; the low end is a different way
// to play, not a weaker one. In a new second-table town every character
// gets the four new traits from the seed, without drawing from any random
// stream, so nothing else in the town changes. The player starts in the
// middle of each, as with the outgoing level.
//
// This first slice gives Nerves its effect: an focused character
// (7 or more) carries embarrassment, irritation and the wear of hearing
// complaints half as long again before each step fades, and a calm one
// (3 or less) half as long. Being pleased is unaffected. Curious, Careful and
// Warm are in place for the slices that use them.
const workerOutgoingVersion = 60

// workerOutgoing is where a worker's outgoing level starts.
func (b *Town) workerOutgoing(role string) int {
	return seededOutgoing(seededSample(b.Seed, "confidence/"+role, 0))
}

const (
	traitMiddle   = 5
	focusedLevel  = 7
	calmLevel     = 3
	traitsVersion = 58
)

// Trait is one personality level, named as Slop Town names it.
type Trait struct {
	Name  string
	Level int
}

var traitNames = []string{"curious", "careful", "warm", "nerves"}

// traitSeedName is the name a trait's seed draw uses. Careful was first named
// Steady (renamed by the owner, 30 November 2026); its draw keeps that name so
// every town generates the same people.
func traitSeedName(name string) string {
	if name == "careful" {
		return "steady"
	}
	return name
}

func (e *SpatialEntity) trait(name string) *int {
	switch name {
	case "curious":
		return &e.Curious
	case "careful":
		return &e.Careful
	case "warm":
		return &e.Warm
	}
	return &e.Nerves
}

// giveTraits seeds every character's personality in a new town.
func (b *Town) giveTraits() {
	if b.ContentVersion < traitsVersion {
		return
	}
	player := url.PathEscape(b.WorldID) + "/player"
	if b.ContentVersion >= workerOutgoingVersion {
		for _, post := range b.staffPosts() {
			role := post.LocalID()
			id := url.PathEscape(b.WorldID) + "/" + role
			if e := b.Entities[id]; e.Kind == Actor && e.Outgoing == 0 {
				e.Outgoing = b.workerOutgoing(role)
				b.Entities[id] = e
			}
		}
	}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		if id == player && b.ContentVersion >= roleLinkedVersion && b.Town != "" {
			b.seedPlayerNature(&e)
		} else if id == player {
			for _, name := range traitNames {
				*e.trait(name) = b.startingTrait(id, name)
			}
		} else {
			b.seedTraits(id, &e)
		}
		b.Entities[id] = e
	}
}

// startingTrait is the original trait draw, before life in town changes it.
// The player starts in the middle in these content versions. Stable seeded
// expression styles use this same source rather than a mutable trait.
func (b *Town) startingTrait(id, name string) int {
	if id == b.playerID() && (b.ContentVersion < roleLinkedVersion || b.Town == "") {
		return traitMiddle
	}
	return b.seededTrait(id, name)
}

func (b *Town) seededTrait(id, name string) int {
	return 1 + int(seededSample(b.Seed, "trait/"+traitSeedName(name)+"/"+id, 0)%10)
}

// seedTraits gives someone other than the player their traits from the seed.
func (b *Town) seedTraits(id string, e *SpatialEntity) {
	for _, name := range traitNames {
		*e.trait(name) = b.startingTrait(id, name)
	}
}

// Traits lists a character's personality for developer tools.
func (b *Town) Traits(id string) []Trait {
	e := b.Entities[id]
	if e.Nerves == 0 {
		return nil
	}
	var traits []Trait
	if e.Outgoing != 0 {
		traits = append(traits, Trait{"outgoing", e.Outgoing}) // Workers had none before workerOutgoingVersion.
	}
	for _, name := range traitNames {
		traits = append(traits, Trait{name, *e.trait(name)})
	}
	return traits
}

// nervesStep is how long a step of an unsettling feeling lasts for this
// character: longer for the focused, shorter for the calm.
func (b *Town) nervesStep(e SpatialEntity, step int) int {
	switch {
	case b.ContentVersion < traitsVersion || e.Nerves == 0:
		return step
	case e.Nerves >= focusedLevel:
		return step * 3 / 2
	case e.Nerves <= calmLevel:
		return max(1, step/2)
	}
	return step
}

func (b *Town) embarrassedStepFor(e SpatialEntity) int {
	return b.lowStep(e, b.nervesStep(e, b.embarrassedStep()))
}

func (b *Town) irritatedStepFor(e SpatialEntity) int {
	return b.lowStep(e, b.nervesStep(e, b.irritatedStep()))
}

// longestStep is the longest a step of an unsettling feeling could have been
// set to for this character: a feeling started in a low mood can outlast it.
func (b *Town) longestStep(e SpatialEntity, step int) int {
	low := e
	low.Mood = -maxMood
	return b.lowStep(low, b.nervesStep(e, step))
}

func (b *Town) validTraits(id string, e SpatialEntity) error {
	set := 0
	for _, name := range traitNames {
		if level := *e.trait(name); level != 0 {
			set++
			if level < 1 || level > 10 {
				return fmt.Errorf("invalid %s for %q", name, id)
			}
		}
	}
	// Traits are inert before traitsVersion, so a town replayed under older
	// rules may still carry them.
	if set != 0 && (set != len(traitNames) || e.Kind != Actor) {
		return fmt.Errorf("invalid personality for %q", id)
	}
	return nil
}
