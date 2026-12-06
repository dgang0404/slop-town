// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

const castPronounVersion = 133

func (setup BakerySetup) seedCastPronouns(b *Bakery) error {
	if b.ContentVersion < castPronounVersion || setup.Pronouns == nil {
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

func (b *Bakery) validateCastPronouns() error {
	if b.ContentVersion < castPronounVersion {
		return nil
	}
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