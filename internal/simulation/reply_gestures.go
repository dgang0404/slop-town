// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Small gestures with everyday replies (owner's target reading, 8 December
// 2026). From replyGestureVersion, a small-talk reply in someone's voice
// (everyday_voice.go) comes with what they do as they say it, kept in the
// exchange: the porter shrugs, a friend smiles, someone irritated doesn't look
// up. The gesture belongs to the voice, so it varies the same way, and how
// often someone gestures is their own: a seeded draw for the turn, more often
// the more outgoing they are, and always when irritated. Each is a
// catalog row (gesture-id~voice) a pack can replace or leave out; without one
// the reply is told as before.
const replyGestureVersion = 220

var replyGesturePhraseIDs = func() []string {
	ids := []string{"dialogue-say-gesture", "dialogue-ask-gesture"}
	for _, id := range voicedReplies {
		for _, v := range []string{"plain", "curt", "warm", "chatty", "brief"} {
			ids = append(ids, "gesture-"+id+"~"+v)
		}
	}
	return ids
}()

// gestureOdds is out of ten: the chance someone of middling nature gestures
// with a reply, before their outgoing level (placeholders to tune).
const gestureOdds = 3

// replyGesture is what someone does as they give this reply in this voice, if
// they do anything this turn.
func (b *Town) replyGesture(id, voice, speaker string, tick int64) string {
	if b.ContentVersion < replyGestureVersion || b.griefStillsGesture(speaker, voice) { // grief_voice.go
		return ""
	}
	if voice != "curt" && int(seededSample(b.Seed, "gesture/"+speaker+"/"+id, uint64(tick))%10) >= gestureOdds+b.Entities[speaker].Outgoing/2 {
		return ""
	}
	return b.phrase("gesture-"+id+"~"+voice, "")
}

func (b *Town) gestureMessage(name, words, gesture, reply string) string {
	vars := map[string]string{"name": name, "words": words, "gesture": gesture, "reply": reply}
	if strings.HasSuffix(words, "?") {
		return b.fillPhrase("dialogue-ask-gesture", "You ask, “"+words+"”\nThe "+name+" "+gesture+". “"+reply+"”", vars)
	}
	return b.fillPhrase("dialogue-say-gesture", "You say, “"+words+"”\nThe "+name+" "+gesture+". “"+reply+"”", vars)
}
