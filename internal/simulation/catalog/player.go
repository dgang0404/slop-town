// SPDX-License-Identifier: GPL-3.0-or-later
package catalog

// PlayerRole is one seeded way the opening describes the player's situation.
type PlayerRole struct {
	ID, Label string
}

// PlayerProfile is a seeded role and pronouns for the person the player embodies.
type PlayerProfile struct {
	RoleID, Role, Subject, Object, Possessive string
}

// PlayerReason is why the player is in town: its name in the new-game menu,
// the sentence told before the game begins, and what they say of it when they
// introduce themselves.
type PlayerReason struct {
	ID, Label, Line, Told string
	Local                 bool // Only a local's, and a local has only these.
}

// RoleAbilityDelta nudges one starting ability for a seeded player role.
type RoleAbilityDelta struct {
	Name  string
	Delta int
}

// CastIdentity is one person's saved identity and who they are drawn to.
// The two are chosen separately from their name, personality and pronouns.
type CastIdentity struct {
	Label, Phrase, Attraction string
}
