// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestPlayerRoleNudgesStartingAbilities(t *testing.T) {
	t.Parallel()
	roles := map[string]bool{}
	for seed := int64(1); seed <= 24; seed++ {
		b := townWith(t, seed, TownVillage, 0, -1, nil).town
		player := b.Entities[b.playerID()]
		if player.PlayerRoleID == "" {
			t.Fatal(seed, "missing role id")
		}
		roles[player.PlayerRoleID] = true
		if player.Curious == traitMiddle && player.Careful == traitMiddle && player.Warm == traitMiddle && player.Nerves == traitMiddle && player.Outgoing == traitMiddle {
			t.Fatal(seed, "every trait stayed in the middle")
		}
		expect := SpatialEntity{Kind: Actor}
		b.seedPlayerStats(&expect)
		b.seedPlayerNature(&expect)
		deltas, err := lexicon.PlayerRoleAbilities(player.PlayerRoleID)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range deltas {
			b.nudgePlayerAbility(&expect, row.Name, row.Delta)
		}
		b.evenOut(b.playerID(), abilitiesOf(&expect)) // The same total for everybody (even_starts.go).
		if player.Strength != expect.Strength || player.Intellect != expect.Intellect || player.Charm != expect.Charm ||
			player.Coordination != expect.Coordination || player.Perception != expect.Perception || player.EmotionalEndurance != expect.EmotionalEndurance ||
			player.Outgoing != expect.Outgoing || player.Curious != expect.Curious || player.Careful != expect.Careful ||
			player.Warm != expect.Warm || player.Nerves != expect.Nerves {
			t.Fatal(seed, player.PlayerRoleID, player, expect)
		}
	}
	for _, id := range []string{"newcomer", "traveler", "visitor", "drifter"} {
		if !roles[id] {
			t.Fatal("a village run never saved role", id)
		}
	}
}
