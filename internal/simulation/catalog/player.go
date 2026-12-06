// SPDX-License-Identifier: GPL-3.0-or-later
package catalog

// PlayerProfile is a seeded role and pronouns for the person the player embodies.
type PlayerProfile struct {
	Role, Subject, Object, Possessive string
}

// CastIdentity is one person's saved identity and who they are drawn to.
// The two are chosen separately from their name, personality and pronouns.
type CastIdentity struct {
	Label, Phrase, Attraction string
}
