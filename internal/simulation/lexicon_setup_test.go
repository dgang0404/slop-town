// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "github.com/dgang0404/slop-town/internal/storage/lexicon"

func init() {
	if ApplyBundledLexicon == nil {
		ApplyBundledLexicon = func(setup *TownSetup) { *setup = townCatalog(*setup) }
	}
}

// townCatalog fills catalog callbacks sized towns need from version 127 onward.
func townCatalog(setup TownSetup) TownSetup {
	if setup.Workplace == nil {
		setup.Workplace = lexicon.Workplace
	}
	if setup.Furnishings == nil {
		setup.Furnishings = lexicon.Furnishings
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
	if setup.StreetBusinesses == nil {
		setup.StreetBusinesses = lexicon.StreetBusinesses
		setup.Settings = lexicon.Settings
		setup.PlaceRoles = lexicon.PlaceRoles
	}
	if setup.Wares == nil {
		setup.Wares = lexicon.Wares
		setup.Bugs = lexicon.Bugs
	}
	return setup
}

// withoutSizedTownExtras drops fields a sized town adds beyond a second-table practice bakery.
func withoutSizedTownExtras(e SpatialEntity) SpatialEntity {
	e.PronounSubject, e.PronounObject, e.PronounPossessive = "", "", ""
	e.Identity, e.IdentityPhrase, e.Attraction = "", "", ""
	e.LowAt, e.GoodAt = 0, 0
	e.OutgoingStart = 0
	e.IdentityName, e.PlayerRole, e.PlayerRoleID = "", "", ""
	return e
}

// fullTown is a test's town: a full town from the seed, a village unless the
// setup asks for another size, with the word catalog. Tests build their
// scenes in it with people given from outside (given.go), not in the old
// practice bakery (docs/plans/full-town-cleanup.md).
func fullTown(setup TownSetup) TownSetup {
	setup.SecondTable, setup.MinuteClock = true, true
	if setup.Town == "" {
		setup.Town = TownVillage
	}
	return townCatalog(setup)
}
