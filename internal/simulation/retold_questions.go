// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Questions retold in a running conversation (owner's target reading,
// 8 December 2026). From retoldVersion, an everyday question asked of someone
// the speaker was talking with on the turn before is told briefly, as a
// sentence, rather than quoted again: “You ask how she's holding up.”, then
// the reply. The exchange keeps the words said. Questions in the speaker's
// own words (a greeting, “what's up”) and anything about a particular person
// or account stay quoted. Each retelling is a catalog row (retold-topic).
const retoldVersion = 221

// retoldTopics are the questions that can be retold, by topic.
var retoldTopics = []string{"condition", "help", "work", "conversation", "hearsay", "sounds", "mind"}

var retoldPhraseIDs = func() []string {
	ids := []string{"dialogue-retold-reply", "dialogue-retold-gesture"}
	for _, topic := range retoldTopics {
		ids = append(ids, "retold-"+topic)
	}
	return ids
}()

// retoldMessage is the exchange told with its question retold, or "" if it
// isn't one to retell.
func (b *Town) retoldMessage(x Exchange, line SpeechLine, speaker, listener string) string {
	if b.ContentVersion < retoldVersion || x.Reply == "" || line.Source != 0 || !strings.HasSuffix(x.Words, "?") {
		return ""
	}
	e := b.Entities[speaker]
	if e.TalkedTo != listener || e.TalkedAt != b.now-1 {
		return "" // Not already talking: the first question is quoted.
	}
	topic := line.Topic
	if topic == "" || !strings.HasPrefix(line.Intent, "ask") {
		return ""
	}
	they := b.subjectFrom(narrationPronounVersion, listener)
	are, have := they+"'s", they+"'s"
	if they == "they" {
		are, have = "they're", "they've"
	}
	retold := ""
	for _, t := range retoldTopics {
		if t == topic {
			retold = b.fillPhrase("retold-"+topic, "", map[string]string{
				"they're": are, "they've": have, "their": b.possessiveFrom(narrationPronounVersion, listener),
			})
		}
	}
	if retold == "" {
		return ""
	}
	vars := map[string]string{"retold": retold, "name": b.Entities[listener].Name, "reply": x.Reply, "gesture": x.Gesture}
	if x.Gesture != "" {
		return b.fillPhrase("dialogue-retold-gesture", retold+"\nThe "+vars["name"]+" "+x.Gesture+". “"+x.Reply+"”", vars)
	}
	return b.fillPhrase("dialogue-retold-reply", retold+"\nThe "+vars["name"]+" replies, “"+x.Reply+"”", vars)
}
