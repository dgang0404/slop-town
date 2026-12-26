// SPDX-License-Identifier: GPL-3.0-or-later
// Package bootstrap wires bundled catalog lexicon into simulation generation.
package bootstrap

import (
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func init() {
	simulation.ApplyBundledLexicon = func(setup *simulation.TownSetup) {
		if setup.Workplace == nil {
			setup.Workplace = lexicon.Workplace
		}
		if setup.FoodCatalog == nil {
			setup.FoodCatalog = lexicon.Food
		}
		if setup.RoomFixtures == nil {
			setup.RoomFixtures = lexicon.RoomFixtures
		}
		if setup.Phrases == nil {
			setup.Phrases = lexicon.Pattern
		}
		if setup.Pronouns == nil {
			setup.Pronouns = lexicon.Pronouns
		}
		if setup.PlayerProfile == nil {
			setup.PlayerProfile = lexicon.PlayerProfile
		}
		if setup.PlayerRoleAbilities == nil {
			setup.PlayerRoleAbilities = lexicon.PlayerRoleAbilities
		}
		if setup.CastIdentity == nil {
			setup.CastIdentity = lexicon.CastIdentity
		}
		if setup.LawOffices == nil {
			setup.LawOffices = lexicon.LawOffices
		}
		if setup.StreetBusinesses == nil {
			setup.StreetBusinesses = lexicon.StreetBusinesses
		}
		if setup.Wares == nil {
			setup.Wares = lexicon.Wares
		}
		if setup.PlaceRoles == nil {
			setup.PlaceRoles = lexicon.PlaceRoles
		}
		if setup.Settings == nil {
			setup.Settings = lexicon.Settings
		}
		if setup.RegionPlaces == nil {
			setup.RegionPlaces = lexicon.RegionPlaces
		}
		if setup.VeganFood == nil {
			setup.VeganFood = lexicon.VeganFood
		}
		if setup.Bugs == nil {
			setup.Bugs = lexicon.Bugs
		}
		if setup.Crops == nil {
			setup.Crops = lexicon.Crops
		}
	}
}
