// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// After a private evening the adult pack may replace the ordinary mood line
// ("You're glad of the people about the place.") with one that belongs to
// the evening (owner, 26 December 2026). Without those lists the ordinary
// line stays. Only the player sees it, as every mood line is theirs.

func (b *Town) closeMoodWords(id string, tick int64) (string, bool) {
	if id != b.playerID() || !b.closeCompany() || b.moodShift(b.Entities[id]) != 1 {
		return "", false // Low moods keep their own wording; this replaces the glad-of-people line.
	}
	went, other := b.closeMoodWent(id, tick)
	if went == "" {
		return "", false
	}
	list := "cl_mood_" + went
	if !b.hasWordList(list) {
		return "", false
	}
	return b.closeWords(id, other, b.pickWord(list, fmt.Sprintf("close/mood/%s/%s/%d", id, went, townDay(tick)))), true
}

// closeMoodWent is how the player's latest private evening ended, if it
// ended within the pillow hour and a half.
func (b *Town) closeMoodWent(id string, tick int64) (went, other string) {
	e := b.Entities[id]
	var at int64
	for who, bond := range e.Bonds {
		if bond.CloseAt == 0 || tick < bond.CloseAt || tick-bond.CloseAt > pillowWithin {
			continue
		}
		if bond.CloseAt >= at {
			at, went, other = bond.CloseAt, bond.CloseWent, who
		}
	}
	return went, other
}

// closeMoodRemembered is the journal's words for an after-evening mood line.
func (b *Town) closeMoodRemembered(text string) (string, bool) {
	if !b.closeCompany() {
		return "", false
	}
	_, other := b.closeMoodWent(b.playerID(), b.now)
	for _, went := range []string{"close", "awkward", "flat", "stopped"} {
		list := "cl_mood_" + went
		if !b.hasWordList(list) {
			continue
		}
		for _, line := range b.wordList(list) {
			if line == text || b.closeWords(b.playerID(), other, line) == text {
				me := "cl_mood_" + went + "_me"
				if b.hasWordList(me) {
					return b.pickWord(me, "close/mood/me/"+went), true
				}
				return text, true
			}
		}
	}
	return "", false
}
