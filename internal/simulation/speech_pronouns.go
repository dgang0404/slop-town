// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A sentence about a particular person uses the pronouns saved for them, in
// a sized town. Anyone without saved pronouns, and a practice town, keeps
// they, them and their.

func (b *Town) pronounSubject(id string) string {
	return b.savedPronoun(id, func(e SpatialEntity) string { return e.PronounSubject }, "they")
}

func (b *Town) pronounObject(id string) string {
	return b.savedPronoun(id, func(e SpatialEntity) string { return e.PronounObject }, "them")
}

func (b *Town) savedPronoun(id string, pick func(SpatialEntity) string, fallback string) string {
	if !b.sized() {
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

func (b *Town) pronounPossessive(id string) string {
	return b.savedPronoun(id, func(e SpatialEntity) string { return e.PronounPossessive }, "their")
}

func (b *Town) pronounReflexive(id string) string {
	switch b.pronounSubject(id) {
	case "she":
		return "herself"
	case "he":
		return "himself"
	default:
		return "themselves"
	}
}

// notBreathing is “She isn't breathing” or “They aren't breathing”.
func (b *Town) notBreathing(id string) string {
	if b.sized() {
		return b.notBreathingLine(id)
	}
	sub := b.pronounSubject(id)
	if sub == "they" {
		return "They aren't breathing"
	}
	return capitalized(sub) + " isn't breathing"
}
