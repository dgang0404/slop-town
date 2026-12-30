// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"

	"github.com/dgang0404/slop-town/internal/simulation/catalog"
)

// A sized town saves an identity and an attraction for every grown
// person. The draws do not use their name, personality or pronouns.
// namedAs names someone with their saved identity, “Hazel, a trans woman”, for
// the developers' listings and the Creep Sheet (Ties). Play never says it of
// anyone: not at a glance, nor in another's words (owner, 20 December 2026).
func (b *Town) namedAs(id string) string {
	name := b.theName(id)

	phrase := b.Entities[id].IdentityPhrase
	if phrase == "" {
		return name
	}
	return name + ", " + phrase
}

func (setup TownSetup) seedCastIdentity(b *Town) error {
	if setup.CastIdentity == nil {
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
		if id == b.playerID() {
			if asked := b.asked().Genitals; asked != "" && b.asked().Identity == "" && setup.Identities != nil {
				if fitted, err := setup.identityFitting(identity, asked, func(part string) uint64 {
					return seededSample(b.Seed, part+"/"+id, 0)
				}); err != nil {
					return err
				} else {
					identity = fitted
				}
			}
			if identity, err = setup.askIdentity(b, identity); err != nil { // self.go
				return err
			}
			if asked := b.asked().Genitals; asked != "" && !genitalsFit(identity.Label, asked) {
				return fmt.Errorf("that body does not fit %q", identity.Label)
			}
		}
		// Only a new cast takes these defaults. A chosen set wins,
		// and restoring an existing town never passes through here.
		if actor.PronounSubject == "" || (id == b.playerID() && b.asked().Pronouns == "") {
			set := identityPronouns(identity.Label)
			actor.PronounSubject, actor.PronounObject, actor.PronounPossessive = set[0], set[1], set[2]
		}
		actor.Identity = identity.Label
		actor.IdentityPhrase = identity.Phrase
		actor.Attraction = identity.Attraction
		b.Entities[id] = actor
	}
	return nil
}

// identityFitting keeps a drawn identity when it can have the body the
// player asked for, and otherwise picks one that can.
func (setup TownSetup) identityFitting(drawn catalog.CastIdentity, body string, draw func(string) uint64) (catalog.CastIdentity, error) {
	if genitalsFit(drawn.Label, body) {
		return drawn, nil
	}
	identities, _, err := setup.Identities()
	if err != nil {
		return drawn, err
	}
	var fit []catalog.CastIdentity
	for _, who := range identities {
		if genitalsFit(who.Label, body) {
			fit = append(fit, who)
		}
	}
	if len(fit) == 0 {
		return drawn, fmt.Errorf("no identity fits that body")
	}
	picked := fit[draw("identity-body")%uint64(len(fit))]
	picked.Attraction = drawn.Attraction
	return picked, nil
}

func (b *Town) validateCastIdentity() error {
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
	phrase := b.Entities[id].IdentityPhrase
	if phrase == "" {
		return ""
	}

	return b.castIdentitySentence(phrase)
}

// CastIdentityOf returns the identity and attraction saved for this person.
func (b *Town) CastIdentityOf(actor string) (identity, attraction string, ok bool) {
	person := b.Entities[actor]
	if person.Identity == "" {
		return "", "", false
	}
	return person.Identity, person.Attraction, true
}
