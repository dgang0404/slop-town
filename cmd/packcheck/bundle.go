// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// checkBundle checks a bundle's packs one by one and all together, and makes a
// few towns with them. release refuses an adult pack among them.
func checkBundle(b content.Bundle, release bool) error {
	if err := content.CheckBundle(b); err != nil {
		return err
	}
	for _, id := range b.Packs {
		if _, err := check(id, release); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
	}
	dirs, err := content.Resolve(b.Packs)
	if err != nil {
		return err
	}
	lists, err := content.ComposeWithWords(dirs, lexicon.Pattern)
	if err != nil {
		return err
	}
	for _, seed := range []int64{7, 21, 42} {
		setup := simulation.TownSetup{
			Town: simulation.TownVillage, Difficulty: simulation.Easy, Content: lists,
			Workplace: lexicon.Workplace, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures,
			Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile,
			PlayerRoleAbilities: lexicon.PlayerRoleAbilities, PlayerRoles: lexicon.PlayerRoles, PlayerReasons: lexicon.PlayerReasons, CastIdentity: lexicon.CastIdentity, Identities: lexicon.Identities,
		}
		if err := setup.Sound(simulation.Scope{WorldID: "town", TimelineID: "main"}, seed); err != nil {
			return fmt.Errorf("a town made with it, seed %d: %w", seed, err)
		}
	}
	return nil
}
