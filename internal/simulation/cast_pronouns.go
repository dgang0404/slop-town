// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

func identityPronouns(identity string) [3]string {
	switch identity {
	case "woman", "trans woman":
		return givenPronouns["she"]
	case "man", "trans man":
		return givenPronouns["he"]
	default:
		return givenPronouns["they"]
	}
}

// A host may supply a pronoun list without supplying identities.
func (setup TownSetup) seedCastPronouns(b *Town) error {
	if setup.Pronouns == nil {
		return nil
	}
	for id, actor := range b.Entities {
		if actor.Kind != Actor || actor.PronounSubject != "" || actor.Dead || b.isChild(id) {
			continue
		}
		subject, object, possessive, err := setup.Pronouns(func(role string) uint64 {
			return seededSample(b.Seed, "pronouns/"+id+"/"+role, 0)
		})
		if err != nil {
			return err
		}
		actor.PronounSubject = subject
		actor.PronounObject = object
		actor.PronounPossessive = possessive
		b.Entities[id] = actor
	}
	return nil
}

func (b *Town) validateCastPronouns() error {
	for id, actor := range b.Entities {
		if actor.Kind != Actor || actor.Dead || b.isChild(id) {
			continue
		}
		if actor.PronounSubject == "" || actor.PronounObject == "" || actor.PronounPossessive == "" {
			return fmt.Errorf("missing pronouns for %q", id)
		}
	}
	return nil
}
