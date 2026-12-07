// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// playerSeededStatsVersion draws the player's starting stats from the seed on
// a sized town, as residents get theirs. Difficulty still sets them on practice
// towns and before this version. Role nudges from version 139 apply after.
const playerSeededStatsVersion = 140

func (b *Town) seedsPlayerStats() bool {
	return b.ContentVersion >= playerSeededStatsVersion && b.Town != ""
}

// seedPlayerStats fills e with the player's drawn starting stats before role nudges.
func (b *Town) seedPlayerStats(e *SpatialEntity) {
	id := b.playerID()
	e.Strength = 2 + int(seededSample(b.Seed, "strength/"+id, 0)%6)
	e.Intellect = 2 + int(seededSample(b.Seed, "intellect/"+id, 0)%7)
	e.Charm = 2 + int(seededSample(b.Seed, "charm/"+id, 0)%7)
	e.Coordination = 2 + int(seededSample(b.Seed, "coordination/"+id, 0)%7)
	e.Perception = min(max(perceptionAptitude(b.Seed, id)/2, 1), maxPerception)
	e.EmotionalEndurance = 3 + int(seededSample(b.Seed, "emotional-endurance/"+id, 0)%6)
}
