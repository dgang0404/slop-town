// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// castIdentityVersion saves an identity and an attraction for every grown
// person. The draws do not use their name, personality or pronouns.
const castIdentityVersion = 136

// familyIdentityVersion names a saved identity in a sentence that is already
// about that person: a marriage, a courtship, or the day someone married them.
const familyIdentityVersion = 137

// namedAs is how a sentence names this person. From familyIdentityVersion a
// saved identity follows the name: “Hazel, a trans woman”.
func (b *Town) namedAs(id string) string {
	name := b.theName(id)
	if b.ContentVersion < familyIdentityVersion {
		return name
	}
	phrase := b.Entities[id].IdentityPhrase
	if phrase == "" {
		return name
	}
	return name + ", " + phrase
}

func (setup TownSetup) seedCastIdentity(b *Town) error {
	if b.ContentVersion < castIdentityVersion || setup.CastIdentity == nil {
		return nil
	}
	for id, actor := range b.Entities {
		if actor.Kind != Actor || actor.Dead || b.isChild(id) || actor.Identity != "" {
			continue
		}
		identity, err := setup.CastIdentity(func(part string) uint64 {
			return seededSample(b.Seed, part+"/"+id, 0)
		})
		if err != nil {
			return err
		}
		actor.Identity = identity.Label
		actor.IdentityPhrase = identity.Phrase
		actor.Attraction = identity.Attraction
		b.Entities[id] = actor
	}
	return nil
}

func (b *Town) validateCastIdentity() error {
	if b.ContentVersion < castIdentityVersion {
		return nil
	}
	for id, actor := range b.Entities {
		if actor.Kind != Actor || actor.Dead || b.isChild(id) {
			continue
		}
		if actor.Identity == "" || actor.IdentityPhrase == "" || actor.Attraction == "" {
			return fmt.Errorf("missing identity for %q", id)
		}
	}
	return nil
}

// identitySentence is the player's own "You are a trans woman.", or "" when
// this town has no saved identity.
func (b *Town) identitySentence(id string) string {
	if b.ContentVersion < castIdentityVersion {
		return ""
	}
	phrase := b.Entities[id].IdentityPhrase
	if phrase == "" {
		return ""
	}
	if b.ContentVersion >= identityPronounWordingVersion {
		return b.castIdentitySentence(phrase)
	}
	return "You are " + phrase + "."
}

// CastIdentityOf returns the identity and attraction saved for this person.
func (b *Town) CastIdentityOf(actor string) (identity, attraction string, ok bool) {
	if b.ContentVersion < castIdentityVersion {
		return "", "", false
	}
	person := b.Entities[actor]
	if person.Identity == "" {
		return "", "", false
	}
	return person.Identity, person.Attraction, true
}
