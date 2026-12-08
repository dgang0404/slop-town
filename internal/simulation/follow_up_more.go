// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// More of the thread (owner decision, 7 December 2026: more follow-ups).
// From followUpMoreVersion:
//   - Someone who has died is asked about in the past: “What was Lina Rossi
//     like?”, and remembered so: “I was fond of her. I miss her.”
//   - A lie found out: “What did they tell you?” “Something they said they'd
//     seen. None of it was true.”
//   - A wedding: “How did you two meet?” How they met isn't kept, so the
//     answer is in their nature and claims nothing: someone outgoing got
//     talking and never stopped; anyone else says it took a while to notice.
const followUpMoreVersion = 213

var followUpMorePhraseIDs = []string{
	"follow-up-like-past", "like-was-fond", "like-was-trust", "like-was-wary", "like-was-unsure",
	"follow-up-lie", "thing-lie", "follow-up-wed", "thing-wed-outgoing", "thing-wed",
}

// pastTense reports whether someone is asked about in the past.
func (b *Town) pastTense(about string) bool {
	return b.ContentVersion >= followUpMoreVersion && b.Entities[about].Dead
}

func (b *Town) likeQuestion(who, about string) string {
	if b.pastTense(about) {
		return b.fillPhrase("follow-up-like-past", "What was "+who+" like?", map[string]string{"who": who})
	}
	return b.fillPhrase("follow-up-like", "What's "+who+" like?", map[string]string{"who": who})
}

// pastLikeReply is the listener's view of someone who has died.
func (b *Town) pastLikeReply(listener, about string) string {
	them := b.objectFrom(narrationPronounVersion, about)
	vars := map[string]string{"them": them}
	switch {
	case b.distrusts(listener, about):
		return b.fillPhrase("like-was-wary", "I was wary of "+them+", if I'm honest. I'd never have wished it, though.", vars)
	case b.likes(listener, about):
		return b.fillPhrase("like-was-fond", "I was fond of "+them+". I miss "+them+".", vars)
	case b.trusts(listener, about):
		return b.fillPhrase("like-was-trust", "Someone I could trust.", vars)
	}
	return b.fillPhrase("like-was-unsure", "I didn't know "+them+" as well as I'd have liked.", vars)
}

// moreThingLine is the question about a lie or a wedding.
func (b *Town) moreThingLine(m KeptMemory) string {
	if b.ContentVersion < followUpMoreVersion {
		return ""
	}
	switch m.Kind {
	case memoryLie:
		return b.phrase("follow-up-lie", "What did they tell you?")
	case memoryWed:
		return b.phrase("follow-up-wed", "How did you two meet?")
	}
	return ""
}

func (b *Town) moreThingReply(listener string, m KeptMemory) (string, bool) {
	if b.ContentVersion < followUpMoreVersion {
		return "", false
	}
	switch m.Kind {
	case memoryLie:
		return b.phrase("thing-lie", "Something they said they'd seen. None of it was true."), true
	case memoryWed:
		if b.Entities[listener].Outgoing >= outgoingLevel {
			return b.phrase("thing-wed-outgoing", "We got talking one day and never really stopped."), true
		}
		return b.phrase("thing-wed", "Quietly. It took us a while to notice."), true
	}
	return "", false
}
