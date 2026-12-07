// SPDX-License-Identifier: GPL-3.0-or-later
// Code generated from cmd/sloptown/journal.en.json recap voices; do not edit by hand.
package simulation

const journalRecapVoiceWordingVersion = 157

var journalRecapVoicePhraseIDs = []string{
	"recap-voice-low-beat-met",
	"recap-voice-low-beat-death",
	"recap-voice-low-beat-found-dead",
	"recap-voice-low-beat-goal",
	"recap-voice-low-beat-let-in",
	"recap-voice-low-felt-after-low",
	"recap-voice-low-felt-after-pleased",
	"recap-voice-low-quiet-morning",
	"recap-voice-low-quiet-afternoon",
	"recap-voice-low-quiet-evening",
	"recap-voice-low-quiet-night",
	"recap-voice-low-quiet-day",
	"recap-voice-low-quiet-days",
	"recap-voice-bright-beat-met",
	"recap-voice-bright-beat-let-in",
	"recap-voice-bright-beat-goal",
	"recap-voice-bright-felt-after-pleased",
	"recap-voice-bright-quiet-morning",
	"recap-voice-bright-quiet-afternoon",
	"recap-voice-bright-quiet-evening",
	"recap-voice-bright-quiet-night",
	"recap-voice-bright-quiet-day",
	"recap-voice-bright-quiet-days",
	"recap-voice-blunt-beat-met",
	"recap-voice-blunt-beat-lie-found",
	"recap-voice-blunt-beat-slip",
	"recap-voice-blunt-beat-accused-by",
	"recap-voice-blunt-beat-rumor",
	"recap-voice-blunt-beat-solved",
	"recap-voice-blunt-felt-after-irritated",
	"recap-voice-blunt-quiet-morning",
	"recap-voice-blunt-quiet-afternoon",
	"recap-voice-blunt-quiet-evening",
	"recap-voice-blunt-quiet-night",
	"recap-voice-blunt-quiet-day",
	"recap-voice-blunt-quiet-days",
	"recap-voice-warm-beat-met",
	"recap-voice-warm-beat-let-in",
	"recap-voice-warm-beat-lie-found",
	"recap-voice-warm-felt-after-pleased",
	"recap-voice-warm-quiet-morning",
	"recap-voice-warm-quiet-afternoon",
	"recap-voice-warm-quiet-evening",
	"recap-voice-warm-quiet-night",
	"recap-voice-warm-quiet-day",
	"recap-voice-warm-quiet-days",
}

var journalRecapVoiceFallback = map[string]string{
	"recap-voice-low-beat-met":               "I met {who}.",
	"recap-voice-low-beat-death":             "{Who} is dead.",
	"recap-voice-low-beat-found-dead":        "I found {who} dead.",
	"recap-voice-low-beat-goal":              "What I'd hoped for came true.",
	"recap-voice-low-beat-let-in":            "{Who} let me in.",
	"recap-voice-low-felt-after-low":         "It sat heavy on me.",
	"recap-voice-low-felt-after-pleased":     "It helped a little.",
	"recap-voice-low-quiet-morning":          "The morning dragged by {where}.",
	"recap-voice-low-quiet-afternoon":        "The afternoon dragged by {where}.",
	"recap-voice-low-quiet-evening":          "The evening dragged by {where}.",
	"recap-voice-low-quiet-night":            "The night crawled by {where}.",
	"recap-voice-low-quiet-day":              "The day dragged by {where}.",
	"recap-voice-low-quiet-days":             "The days dragged by {where}.",
	"recap-voice-bright-beat-met":            "I got to know {who}.",
	"recap-voice-bright-beat-let-in":         "{Who} kindly let me into {possessive} home.",
	"recap-voice-bright-beat-goal":           "Something I'd long hoped for came true at last!",
	"recap-voice-bright-felt-after-pleased":  "It made my day.",
	"recap-voice-bright-quiet-morning":       "The morning passed pleasantly {where}.",
	"recap-voice-bright-quiet-afternoon":     "The afternoon passed pleasantly {where}.",
	"recap-voice-bright-quiet-evening":       "The evening passed pleasantly {where}.",
	"recap-voice-bright-quiet-night":         "The night passed peacefully {where}.",
	"recap-voice-bright-quiet-day":           "The day passed pleasantly {where}.",
	"recap-voice-bright-quiet-days":          "The days passed pleasantly {where}.",
	"recap-voice-blunt-beat-met":             "Met {who}.",
	"recap-voice-blunt-beat-lie-found":       "{Who} lied to me.",
	"recap-voice-blunt-beat-slip":            "{Who} couldn't look me in the eye.",
	"recap-voice-blunt-beat-accused-by":      "{Who} had the nerve to accuse me.",
	"recap-voice-blunt-beat-rumor":           "{Who} passed on some gossip.",
	"recap-voice-blunt-beat-solved":          "I worked out it was {who}, and said so.",
	"recap-voice-blunt-felt-after-irritated": "It annoyed me.",
	"recap-voice-blunt-quiet-morning":        "Nothing happened all morning {where}.",
	"recap-voice-blunt-quiet-afternoon":      "Nothing happened all afternoon {where}.",
	"recap-voice-blunt-quiet-evening":        "Nothing happened all evening {where}.",
	"recap-voice-blunt-quiet-night":          "Nothing happened all night {where}.",
	"recap-voice-blunt-quiet-day":            "Nothing happened all day {where}.",
	"recap-voice-blunt-quiet-days":           "Nothing happened for days {where}.",
	"recap-voice-warm-beat-met":              "I was glad to meet {who}.",
	"recap-voice-warm-beat-let-in":           "{Who} welcomed me into {possessive} home.",
	"recap-voice-warm-beat-lie-found":        "I learned that what {who} told me wasn't true, and I was sorry for it.",
	"recap-voice-warm-felt-after-pleased":    "It warmed my heart.",
	"recap-voice-warm-quiet-morning":         "The morning passed gently {where}.",
	"recap-voice-warm-quiet-afternoon":       "The afternoon passed gently {where}.",
	"recap-voice-warm-quiet-evening":         "The evening passed gently {where}.",
	"recap-voice-warm-quiet-night":           "The night passed gently {where}.",
	"recap-voice-warm-quiet-day":             "The day passed gently {where}.",
	"recap-voice-warm-quiet-days":            "The days passed gently {where}.",
}

func (b *Town) recapVoicePhrase(id string) string {
	if b == nil {
		b = &Town{}
	}
	fallback := journalRecapVoiceFallback[id]
	if fallback == "" {
		return ""
	}
	return b.phrase(id, fallback)
}

func (b *Town) RecapVoiceBeat(voice, kind string) string {
	if voice == "" {
		return ""
	}
	return b.recapVoicePhrase("recap-voice-" + voice + "-beat-" + kind)
}
func (b *Town) RecapVoiceFelt(voice, feeling string) string {
	if voice == "" {
		return ""
	}
	return b.recapVoicePhrase("recap-voice-" + voice + "-felt-" + feeling)
}
func (b *Town) RecapVoiceFeltAfter(voice, feeling string) string {
	if voice == "" {
		return ""
	}
	return b.recapVoicePhrase("recap-voice-" + voice + "-felt-after-" + feeling)
}
func (b *Town) RecapVoiceQuiet(voice, part string) string {
	if voice == "" {
		return ""
	}
	return b.recapVoicePhrase("recap-voice-" + voice + "-quiet-" + part)
}
