// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// A grown-up's body (owner, 26 December 2026): everyone grown has genitals,
// seeded like a look, and the player can pick theirs when the town is made.
// Name and pronouns do not pick a body. Identity does, where the owner said
// so (27 December 2026): with a vulva someone can be a woman or a trans man,
// with a penis a man or a trans woman, and with both, any of them. A
// nonbinary or gender fluid person can have any body. Most people have one,
// not both; the player can pick whichever goes with who they are.
// Children have none. Play never says a body in ordinary talk or in how
// someone looks; the Creep Sheet may, and an adult pack's XXX evening names it.

const bodyFitVersion = 285 // From when a body goes with who someone is.

const (
	GenitalsPenis = "penis"
	GenitalsVulva = "vulva"
	GenitalsBoth  = "both"
)

// GenitalsKinds are the bodies a grown-up can have, in the order they're offered.
func GenitalsKinds() []string { return []string{GenitalsPenis, GenitalsVulva, GenitalsBoth} }

func validGenitals(g string) bool { return slices.Contains(GenitalsKinds(), g) }

// GenitalsAllowed is the bodies this identity may have. Empty identity
// leaves every grown-up body, for a town that has not saved one yet.
func GenitalsAllowed(identity string) []string {
	switch identity {
	case "woman", "trans man", "trans-man":
		return []string{GenitalsVulva, GenitalsBoth}
	case "man", "trans woman", "trans-woman":
		return []string{GenitalsPenis, GenitalsBoth}
	}
	return GenitalsKinds() // Nonbinary and gender fluid people can have any.
}

func genitalsAllowed(identity string) []string { return GenitalsAllowed(identity) }

func genitalsFit(identity, g string) bool {
	return validGenitals(g) && slices.Contains(genitalsAllowed(identity), g)
}

// attractionDrawnTo is who someone must be drawn to, to fancy this identity.
func attractionDrawnTo(identity string) string {
	switch identity {
	case "woman", "trans woman", "trans-woman":
		return "women"
	case "man", "trans man", "trans-man":
		return "men"
	case "nonbinary person", "nonbinary", "trans nonbinary person", "trans-nonbinary", "gender fluid person", "gender-fluid":
		return "nonbinary people"
	}
	return "people of any gender"
}

// seededGenitals is the body the seed gives this person: one that goes with
// who they are, and for a few, both. The draw uses neither name nor pronouns.
func (b *Town) seededGenitals(id string) string {
	identity := b.Entities[id].Identity
	allowed := genitalsAllowed(identity)
	if len(allowed) == 1 {
		return allowed[0]
	}
	n := seededSample(b.Seed, "genitals/"+id, 0) % 20
	if slices.Contains(allowed, GenitalsBoth) && n >= 18 {
		return GenitalsBoth
	}
	if slices.Contains(allowed, GenitalsPenis) && (n < 9 || !slices.Contains(allowed, GenitalsVulva)) {
		return GenitalsPenis
	}
	if slices.Contains(allowed, GenitalsVulva) {
		return GenitalsVulva
	}
	return allowed[0]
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
		if validGenitals(actor.Genitals) && (b.ContentVersion < bodyFitVersion || genitalsFit(actor.Identity, actor.Genitals) || actor.Identity == "") {
			continue
		}
		actor.Genitals = b.seededGenitals(id)
		if id == b.playerID() {
			if asked := b.asked().Genitals; genitalsFit(actor.Identity, asked) {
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
		if b.ContentVersion >= bodyFitVersion && actor.Identity != "" && actor.Genitals != "" && !genitalsFit(actor.Identity, actor.Genitals) {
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
		if asked := b.asked().Genitals; genitalsFit(e.Identity, asked) {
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
	vars := map[string]string{
		"name":        b.shortName(other), // First names, as two people this close would.
		"them":        b.pronounObject(them),
		"their":       b.pronounPossessive(them),
		"theirs":      possessiveAlone(b.pronounPossessive(them)),
		"them_self":   b.pronounReflexive(them),
		"your_parts":  b.closeBodyWord(you, "parts", key),
		"their_parts": b.closeBodyWord(them, "parts", key),
		"your_ready":  b.closeBodyWord(you, "ready", key),
		"their_ready": b.closeBodyWord(them, "ready", key),
		"toy":         b.toyName(you, them),

		"your_identity":  b.Entities[you].IdentityPhrase,
		"their_identity": b.Entities[them].IdentityPhrase,
	}
	for _, g := range []struct{ slot, kind string }{{"cock", GenitalsPenis}, {"cunt", GenitalsVulva}} { // For a telling fitted to two bodies (closeFitted).
		word := g.kind
		if list := "cl_parts_" + g.kind; b.hasWordList(list) {
			word = b.pickWord(list, key+"/"+g.kind)
		}
		vars["your_"+g.slot], vars["their_"+g.slot] = word, word
	}
	return vars
}

// possessiveAlone is a possessive standing by itself: "against hers".
func possessiveAlone(p string) string {
	if strings.HasSuffix(p, "s") {
		return p // His, its.
	}
	return p + "s"
}

// closeBodies is how two bodies go together, yours first: "pv" is a penis and
// a vulva. Someone with both is one or the other for the evening, by the seed.
func (b *Town) closeBodies(speaker, listener string) string {
	you, them := b.closeYouThem(speaker, listener)
	began := int64(0)
	if s := b.closeOf(speaker, listener); s != nil {
		began = s.Tick
	}
	one := func(id string) string {
		g := b.genitalsOf(id)
		if g == GenitalsBoth {
			g = GenitalsKinds()[seededSample(b.Seed, "close/both/"+id, uint64(began))%2]
		}
		if g == GenitalsPenis {
			return "p"
		}
		return "v"
	}
	return one(you) + one(them)
}

// closeFitted is the list a pack wrote for these two bodies ("cl_t4_pv"), or
// the plain one.
func (b *Town) closeFitted(list, speaker, listener string) string {
	if fitted := list + "_" + b.closeBodies(speaker, listener); b.hasWordList(fitted) {
		return fitted
	}
	return list
}

// closeSentences starts each sentence with a capital, whatever its slot was
// filled with.
func closeSentences(text string) string {
	out, start := []rune(text), true
	for i, r := range out {
		switch {
		case start && unicode.IsLetter(r):
			out[i], start = unicode.ToUpper(r), false
		case (r == '.' || r == '!' || r == '?') && i+1 < len(out) && out[i+1] == ' ':
			start = true
		case !unicode.IsSpace(r) && r != '"' && r != '“':
			start = false
		}
	}
	return string(out)
}

// closeWords fills an evening telling: "you" is the player, "they" the other.
func (b *Town) closeWords(speaker, listener, text string) string {
	if text == "" {
		return ""
	}
	return closeSentences(fillVars(text, b.closeBodyVars(speaker, listener)))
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
