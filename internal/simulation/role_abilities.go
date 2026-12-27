// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// A sized town seeds the player's nature and nudges their starting
// abilities from the saved role. Practice towns fix every trait at the
// middle and every stat at the difficulty.
func (setup TownSetup) applyPlayerRoleAbilities(b *Town) error {
	if b.Town == "" || setup.PlayerRoleAbilities == nil {
		return nil
	}
	id := b.playerID()
	player := b.Entities[id]
	if player.PlayerRoleID == "" {
		return fmt.Errorf("missing player role id")
	}
	b.seedPlayerNature(&player)
	abilities, err := setup.PlayerRoleAbilities(player.PlayerRoleID)
	if err != nil {
		return err
	}
	for _, row := range abilities {
		b.nudgePlayerAbility(&player, row.Name, row.Delta)
	}
	b.askNature(&player) // self.go: what they asked for stands, whatever their background.
	player.OutgoingStart = player.Outgoing
	b.Entities[id] = player
	return nil
}

// seedPlayerNature draws the player's personality from the seed, as residents
// get theirs, instead of fixing every trait at the middle.
func (b *Town) seedPlayerNature(player *SpatialEntity) {
	id := b.playerID()
	for _, name := range traitNames {
		*player.trait(name) = b.seededTrait(id, name)
	}
	player.Outgoing = seededOutgoing(seededSample(b.Seed, "confidence/"+id, 0))
}

func (b *Town) nudgePlayerAbility(player *SpatialEntity, name string, delta int) {
	if delta == 0 {
		return
	}
	switch name {
	case "strength":
		player.Strength = clampAbility(player.Strength+delta, maxStrength)
	case "walking":
		player.Walking = clampAbility(player.Walking+delta, maxWalking)
	case "intellect":
		player.Intellect = clampAbility(player.Intellect+delta, maxIntellect)
	case "charm":
		player.Charm = clampAbility(player.Charm+delta, maxCharm)
	case "coordination":
		player.Coordination = clampAbility(player.Coordination+delta, maxCoordination)
	case "perception":
		player.Perception = clampAbility(player.Perception+delta, maxPerception)
	case "endurance":
		player.EmotionalEndurance = clampAbility(player.EmotionalEndurance+delta, maxEmotionalEndurance)
	case "outgoing":
		player.Outgoing = clampAbility(player.Outgoing+delta, maxOutgoing)
	case "curious", "careful", "warm", "nerves":
		level := clampAbility(*player.trait(name)+delta, 10)
		*player.trait(name) = level
	}
}

func clampAbility(level, max int) int {
	if level < 1 {
		return 1
	}
	if level > max {
		return max
	}
	return level
}

func (b *Town) validatePlayerRoleAbilities() error {
	if b.Town == "" {
		return nil
	}
	player := b.Entities[b.playerID()]
	if player.PlayerRoleID == "" {
		return fmt.Errorf("missing player role id")
	}
	for _, name := range traitNames {
		if level := *player.trait(name); level < 1 || level > 10 {
			return fmt.Errorf("player %s out of range", name)
		}
	}
	if player.Outgoing < 1 || player.Outgoing > maxOutgoing {
		return fmt.Errorf("player outgoing out of range")
	}
	return nil
}
