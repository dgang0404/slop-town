// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var journalPerceptionPhraseIDs = []string{
	"reread-words-fragment", "reread-talking-with", "reread-voices-nearby",
	"reread-confession-overheard",
}

func (b *Town) personalObservation(text string) JournalObservation {
	prefix := b.crouchingBehindPrefix()
	if strings.HasPrefix(text, prefix) || strings.HasPrefix(text, crouchingBehind) {
		return JournalObservation{Kind: Crouching, Text: text}
	}
	if _, kind, ok := b.moodLineFor(text); ok {
		return JournalObservation{Kind: kind, Text: text} // mood_words.go
	}
	for kind := range receiptDescriptions {
		if text == b.perceptionDescription(kind) || text == receiptDescriptions[kind] {
			return JournalObservation{Kind: kind, Text: text}
		}
	}
	return JournalObservation{Text: text}
}

func (b *Town) rereadWordsFragment() string {
	return b.phrase("reread-words-fragment", " You catch a few words nearby, but not who said them.")
}

func (b *Town) rereadTalkingWith(one, other string) string {
	fallback := " You hear " + one + " talking with " + other + "."
	return b.fillPhrase("reread-talking-with", fallback, map[string]string{"one": one, "other": other})
}

func (b *Town) rereadVoicesNearby() string {
	return b.phrase("reread-voices-nearby", " You hear voices nearby.")
}

func (b *Town) rereadConfessionOverheard(lead, words string) string {
	fallback := " " + lead + "“" + words + "” You can't tell who said it."
	return b.fillPhrase("reread-confession-overheard", fallback, map[string]string{"lead": lead, "words": words})
}
