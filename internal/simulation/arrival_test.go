// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// The player has a background and a reason for being in town, chosen or drawn
// from the seed. Choosing them changes nobody else in town.
func TestWhoThePlayerIs(t *testing.T) {
	t.Parallel()
	setup := TownSetup{Difficulty: Hard, Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
		PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity, Town: TownVillage, PlayerRoles: lexicon.PlayerRoles, PlayerReasons: lexicon.PlayerReasons}
	made := func(background, reason string) *Town {
		s := setup
		s.Background, s.Reason = background, reason
		c, err := s.NewCoordinator(Scope{"town", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		return c.town
	}
	drawn, again := made("", ""), made("", "")
	if drawn.Arrival == nil || *drawn.Arrival != *again.Arrival || !strings.Contains(strings.Join(drawn.preview(), "\n"), drawn.Arrival.Line) {
		t.Fatal("the seed gave no reason, or a different one each time", drawn.Arrival)
	}
	picked := made("drifter", "letter")
	if picked.Entities[picked.playerID()].PlayerRoleID != "drifter" || picked.Arrival.ID != "letter" {
		t.Fatal(picked.Arrival)
	}
	for id, e := range drawn.Entities {
		if e.Kind == Actor && id != drawn.playerID() && e.IdentityName != picked.Entities[id].IdentityName {
			t.Fatal("choosing who the player is changed", id)
		}
	}
	for _, bad := range [][2]string{{"nobody", ""}, {"", "nothing"}} {
		s := setup
		s.Background, s.Reason = bad[0], bad[1]
		if _, err := s.NewCoordinator(Scope{"town", "main"}, 42); err == nil {
			t.Fatal("made a town with", bad)
		}
	}
}
