// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestSizedTownDrawsPlayerStatsFromTheSeed(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	player := b.Entities[b.playerID()]
	if player.Strength == startingStrength(b.Difficulty) && player.Intellect == startingIntellect(b.Difficulty) {
		t.Fatal("the player still matched difficulty alone", player.Strength, player.Intellect)
	}
	practice := tableTown(t, Medium).town
	if got := practice.Entities[practice.playerID()].Strength; got != startingStrength(Medium) {
		t.Fatal("practice still uses difficulty", got)
	}
}
