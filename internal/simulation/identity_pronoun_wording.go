// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const identityPronounWordingVersion = 186

var identityPronounPhraseIDs = []string{
	"examine-not-breathing-they", "examine-not-breathing-subject",
	"cast-identity-sentence",
	"overhear-through-door", "overhear-nearby",
}

func (b *Town) notBreathingLine(id string) string {
	sub := b.subjectFrom(narrationPronounVersion, id)
	if sub == "they" {
		return b.phrase("examine-not-breathing-they", "They aren't breathing")
	}
	fallback := capitalized(sub) + " isn't breathing"
	return b.fillPhrase("examine-not-breathing-subject", fallback, map[string]string{"subject": capitalized(sub)})
}

func (b *Town) castIdentitySentence(phrase string) string {
	return b.fillPhrase("cast-identity-sentence", "You are "+phrase+".", map[string]string{"identity": phrase})
}

func (b *Town) overhearThroughDoor(door string) string {
	return b.fillPhrase("overhear-through-door", "Through the "+door+", you catch words: ", map[string]string{"door": door})
}

func (b *Town) overhearNearby() string {
	return b.phrase("overhear-nearby", "You catch words nearby: ")
}
