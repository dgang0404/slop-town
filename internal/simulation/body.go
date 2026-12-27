// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// A grown-up's body (owner, 26 December 2026): everyone grown has genitals,
// seeded like a look, and the player can pick theirs when the town is made.
// The body is independent of name, pronouns and identity: a trans woman may
// have a penis, a nonbinary person picks as anyone else does. Children have
// none. Play never says a body in ordinary talk or in how someone looks;
// the Creep Sheet may, and an adult pack's XXX evening names it.

const (
	GenitalsPenis = "penis"
	GenitalsVulva = "vulva"
	GenitalsBoth  = "both"
)

// GenitalsKinds are the bodies a grown-up can have, in the order they're offered.
func GenitalsKinds() []string { return []string{GenitalsPenis, GenitalsVulva, GenitalsBoth} }

func validGenitals(g string) bool { return slices.Contains(GenitalsKinds(), g) }

// seededGenitals is the body the seed gives this person: most have a penis
// or a vulva, and some have both. The draw uses neither name nor identity.
func (b *Town) seededGenitals(id string) string {
	switch seededSample(b.Seed, "genitals/"+id, 0) % 20 {
	case 18, 19:
		return GenitalsBoth
	case 0, 1, 2, 3, 4, 5, 6, 7, 8:
		return GenitalsPenis
	default:
		return GenitalsVulva
	}
}

// seedGenitals gives every grown-up a body. The player keeps what they asked
// for; everyone else, and a player who left it, takes the seed's.
func (b *Town) seedGenitals() {
	for id, actor := range b.Entities {
		if actor.Kind != Actor || actor.Dead {
			continue
		}
		if b.isChild(id) {
			if actor.Genitals != "" {
				actor.Genitals = ""
				b.Entities[id] = actor
			}
			continue
		}
		if validGenitals(actor.Genitals) {
			continue
		}
		actor.Genitals = b.seededGenitals(id)
		if id == b.playerID() {
			if asked := b.asked().Genitals; validGenitals(asked) {
				actor.Genitals = asked
			}
		}
		b.Entities[id] = actor
	}
}

// fillMissingGenitals gives a save from before bodies a seeded one, so it
// still opens. Children stay without.
func (b *Town) fillMissingGenitals() {
	b.seedGenitals()
}

func (b *Town) validateGenitals() error {
	for id, actor := range b.Entities {
		if actor.Kind != Actor || actor.Dead {
			continue
		}
		if b.isChild(id) {
			if actor.Genitals != "" {
				return fmt.Errorf("child %q has genitals", id)
			}
			continue
		}
		if actor.Genitals != "" && !validGenitals(actor.Genitals) {
			return fmt.Errorf("invalid genitals for %q", id)
		}
	}
	return nil
}

// genitalsOf is this grown-up's body, seeding one if a town skipped that.
func (b *Town) genitalsOf(id string) string {
	e := b.Entities[id]
	if e.Kind != Actor || b.isChild(id) {
		return ""
	}
	if validGenitals(e.Genitals) {
		return e.Genitals
	}
	g := b.seededGenitals(id)
	if id == b.playerID() {
		if asked := b.asked().Genitals; validGenitals(asked) {
			g = asked
		}
	}
	e.Genitals = g
	b.Entities[id] = e
	return g
}

// closeYouThem is who "you" and "they" are in an evening's telling: the
// player when they're in it, otherwise the speaker.
func (b *Town) closeYouThem(speaker, listener string) (you, them string) {
	if speaker == b.playerID() {
		return speaker, listener
	}
	if listener == b.playerID() {
		return listener, speaker
	}
	return speaker, listener
}

// closeBodyWord is how an XXX evening names this person's genitals, from
// the pack's lists, or a plain fallback when the pack has none.
func (b *Town) closeBodyWord(id, kind, key string) string {
	g := b.genitalsOf(id)
	if g == "" {
		return ""
	}
	list := "cl_" + kind + "_" + g
	if b.hasWordList(list) {
		return b.pickWord(list, key+"/"+id)
	}
	switch kind {
	case "ready":
		switch g {
		case GenitalsPenis:
			return "hard"
		case GenitalsVulva:
			return "wet"
		default:
			return "ready"
		}
	default:
		return g
	}
}

// closeBodyVars fills an evening's slots: the other named, and both bodies.
func (b *Town) closeBodyVars(speaker, listener string) map[string]string {
	you, them := b.closeYouThem(speaker, listener)
	other := speaker
	if other == b.playerID() {
		other = listener
	}
	key := fmt.Sprintf("close/body/%s/%s/%d", speaker, listener, b.now)
	return map[string]string{
		"name":        b.theName(other),
		"your_parts":  b.closeBodyWord(you, "parts", key),
		"their_parts": b.closeBodyWord(them, "parts", key),
		"your_ready":  b.closeBodyWord(you, "ready", key),
		"their_ready": b.closeBodyWord(them, "ready", key),
		"toy":         b.toyName(you, them),
	}
}

// closeWords fills an evening telling: "you" is the player, "they" the other.
func (b *Town) closeWords(speaker, listener, text string) string {
	if text == "" {
		return ""
	}
	return fillVars(text, b.closeBodyVars(speaker, listener))
}

// closeSpeechVars fills a spoken evening line: "you" is the person spoken to.
func (b *Town) closeSpeechVars(speaker, listener string) map[string]string {
	vars := b.closeBodyVars(speaker, listener)
	key := fmt.Sprintf("close/body/%s/%s/%d", speaker, listener, b.now)
	vars["your_parts"] = b.closeBodyWord(listener, "parts", key)
	vars["their_parts"] = b.closeBodyWord(speaker, "parts", key)
	vars["your_ready"] = b.closeBodyWord(listener, "ready", key)
	vars["their_ready"] = b.closeBodyWord(speaker, "ready", key)
	return vars
}

// closeSpeechWords fills a spoken evening line's name and body slots.
func (b *Town) closeSpeechWords(speaker, listener, text string) string {
	if text == "" {
		return ""
	}
	return fillVars(text, b.closeSpeechVars(speaker, listener))
}
