// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From hardNewsVersion someone told that another person said they were having
// a hard time answers with concern, not “Thanks for telling me.”, and so the
// teller, not being thanked, feels no glow of pleasure at passing it on (found
// reading the seed-42 base game, where the player told two people the porter
// was having a hard time and was pleased each time). How they say it is their
// own: warmth leads, and the seed picks between two ways at each warmth.
const hardNewsVersion = 235

var hardNewsPhraseIDs = []string{
	"reply-hard-news-warm", "reply-hard-news-warm-2",
	"reply-hard-news", "reply-hard-news-2",
	"reply-hard-news-prickly", "reply-hard-news-prickly-2",
}

var hardNewsFallback = map[string]string{
	"reply-hard-news-warm":      "Oh no. I'm sorry to hear that.",
	"reply-hard-news-warm-2":    "Oh, that's hard. I'm glad you told me.",
	"reply-hard-news":           "I'm sorry to hear that.",
	"reply-hard-news-2":         "That's a pity. I hope it eases.",
	"reply-hard-news-prickly":   "That's a shame.",
	"reply-hard-news-prickly-2": "Hm. These things pass.",
}

// reportReply is how the listener answers an account shared or passed on.
func (b *Town) reportReply(teller, listener string, x Exchange) string {
	if b.ContentVersion < hardNewsVersion {
		return b.reportThanks()
	}
	if !b.toldOfHardTime(teller, x) {
		return b.reportThanks()
	}
	id := "reply-hard-news"
	switch {
	case b.warm(listener):
		id = "reply-hard-news-warm"
	case b.prickly(listener):
		id = "reply-hard-news-prickly"
	}
	if seededSample(b.Seed, "hard-news/"+listener, x.SpeakerSource)%2 == 1 {
		id += "-2"
	}
	return b.phrase(id, hardNewsFallback[id])
}

// toldOfHardTime reports whether the account told is, however it reached the
// teller, someone's own answer that they were having a hard time.
func (b *Town) toldOfHardTime(teller string, x Exchange) bool {
	told, ok := b.entryAt(teller, x.SpeakerSource)
	if !ok {
		return false
	}
	if told.Condition == shaken {
		return true
	}
	if fact, ok := b.reportedObservation(told); ok && fact.Condition == shaken {
		return true
	}
	if fact, ok := b.overheardReport(told); ok && fact.Condition == shaken {
		return true
	}
	_, fact, ok := b.passedOverheard(told)
	return ok && fact.Condition == shaken
}
