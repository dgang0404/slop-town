// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From speechPronounVersion, a sentence about a particular person uses the
// pronouns saved for them. Anyone without saved pronouns, and every older
// town, keeps they, them and their.
const speechPronounVersion = 134

func (b *Town) pronounSubject(id string) string {
	return b.savedPronoun(id, func(e SpatialEntity) string { return e.PronounSubject }, "they")
}

func (b *Town) pronounObject(id string) string {
	return b.savedPronoun(id, func(e SpatialEntity) string { return e.PronounObject }, "them")
}

func (b *Town) savedPronoun(id string, pick func(SpatialEntity) string, fallback string) string {
	if b.ContentVersion < speechPronounVersion {
		return fallback
	}
	if got := pick(b.Entities[id]); got != "" {
		return got
	}
	return fallback
}

// rumorReplyFor is the listener's “Oh? Did she?” about this witness.
func (b *Town) rumorReplyFor(witness string) string {
	subject := b.pronounSubject(witness)
	return b.fillPhrase("rumor-reply", "Oh? Did "+subject+"?", map[string]string{"subject": subject})
}

// saidOfThemselves is “She said she felt fine”, about this person.
func (b *Town) saidOfThemselves(id, rest string) string {
	sub := b.pronounSubject(id)
	return capitalized(sub) + " said " + sub + " " + rest
}

// narrationPronounVersion extends saved pronouns to check-ins, introductions
// and narration. Version 134 keeps those sentences in they, them and their.
const narrationPronounVersion = 135

func (b *Town) subjectFrom(version int, id string) string {
	if b.ContentVersion < version {
		return "they"
	}
	return b.pronounSubject(id)
}

func (b *Town) objectFrom(version int, id string) string {
	if b.ContentVersion < version {
		return "them"
	}
	return b.pronounObject(id)
}

func (b *Town) possessiveFrom(version int, id string) string {
	if b.ContentVersion < version {
		return "their"
	}
	return b.savedPronoun(id, func(e SpatialEntity) string { return e.PronounPossessive }, "their")
}

func (b *Town) reflexiveFrom(version int, id string) string {
	switch b.subjectFrom(version, id) {
	case "she":
		return "herself"
	case "he":
		return "himself"
	default:
		return "themselves"
	}
}

func (b *Town) saidFrom(version int, id, rest string) string {
	sub := b.subjectFrom(version, id)
	return capitalized(sub) + " said " + sub + " " + rest
}

// notBreathing is “She isn't breathing” or “They aren't breathing”.
func (b *Town) notBreathing(id string) string {
	if b.ContentVersion >= identityPronounWordingVersion {
		return b.notBreathingLine(id)
	}
	sub := b.subjectFrom(narrationPronounVersion, id)
	if sub == "they" {
		return "They aren't breathing"
	}
	return capitalized(sub) + " isn't breathing"
}
