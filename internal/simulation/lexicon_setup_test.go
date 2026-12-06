// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "github.com/dgang0404/slop-town/internal/storage/lexicon"

// townCatalog fills catalog callbacks sized towns need from version 127 onward.
func townCatalog(setup BakerySetup) BakerySetup {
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
	return setup
}

// withoutSizedTownExtras drops fields a sized town adds beyond a second-table practice bakery.
func withoutSizedTownExtras(e SpatialEntity) SpatialEntity {
	e.PronounSubject, e.PronounObject, e.PronounPossessive = "", "", ""
	e.IdentityName, e.PlayerRole = "", ""
	return e
}