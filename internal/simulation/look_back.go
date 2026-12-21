// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// A change seen in someone (docs/plans/follow-ups.md, part 4). Someone who
// knows another and sees them looking worn out, or bruised, may say so:
// "You look worn out. Late night?" The answer is true to how they are. Later,
// the same day or the next, they may ask whether it's better, and hear how
// it is now. The player is seen, asked and answers the same way.

const (
	lookNowTopic  = "look-now/"
	lookBackTopic = "look-back"
)

var lookBackIDs = []string{"words-look_now_tired", "words-look_now_bruised", "words-look_now_tired_reply", "words-look_now_bruised_reply", "words-look_back_tired", "words-look_back_bruised"}

// lookChange is what anyone close by can see has changed in someone: worn
// out, or bruised. Empty if nothing shows.
func (b *Town) lookChange(other string) string {
	e := b.Entities[other]
	switch {
	case e.Hurt > 0:
		return "bruised"
	case b.exhausted(e) || b.groggy(e):
		return "tired"
	}
	return ""
}

// lookNowChoice is remarking on a change seen now, once a day for each.
func (b *Town) lookNowChoice(id, other string) (DialogueChoice, bool) {
	kind := b.lookChange(other)
	if kind == "" || b.Phrases[wordListPrefix+"look_now_"+kind] == "" || !b.knowsForTalk(id, other) {
		return DialogueChoice{}, false
	}
	if at, ok := b.Entities[id].SeenChange[kind+"|"+other]; ok && townDay(max(at, -at)-1) == townDay(b.now) {
		return DialogueChoice{}, false
	}
	key := fmt.Sprintf("look/%s/%s/%d", id, other, townDay(b.now))
	return DialogueChoice{Line: SpeechLine{Topic: lookNowTopic + kind, Intent: "personal", Tone: "gentle"}, Words: b.pickWord("look_now_"+kind, key)}, true
}

// lookNow is the remark: kept to ask about later, and answered truly by a
// townsperson (the player answers in their own words).
func (b *Town) lookNow(id, other string, c DialogueChoice) spatialEffect {
	kind := strings.TrimPrefix(c.Line.Topic, lookNowTopic)
	e := b.Entities[id]
	e.SeenChange = setDay(e.SeenChange, kind+"|"+other, b.now+1) // One more, so tick nought counts.
	b.Entities[id] = e
	x := Exchange{Statement: c.Line, Words: c.Words}
	if other != b.playerID() {
		x.Reply = b.pickWord("look_now_"+kind+"_reply", fmt.Sprintf("look/%s/%s/%d", other, id, b.now))
	}
	effect := b.socialEffect(id, other, x)
	effect.entity = e
	return effect
}

// lookSeen is the change this person remarked on in the other, at least an
// hour ago, today or yesterday, and not yet asked about.
func (b *Town) lookSeen(id, other string) (string, int64, bool) {
	for _, kind := range []string{"bruised", "tired"} {
		at, ok := b.Entities[id].SeenChange[kind+"|"+other]
		if at--; ok && at >= 0 && b.now-at >= feelBackAfter && townDay(at) >= townDay(b.now)-1 {
			return kind, at, true
		}
	}
	return "", 0, false
}

// lookBackChoice is asking whether it's better.
func (b *Town) lookBackChoice(id, other string) (DialogueChoice, bool) {
	kind, at, ok := b.lookSeen(id, other)
	if !ok || !b.knowsForTalk(id, other) {
		return DialogueChoice{}, false
	}
	return DialogueChoice{Line: SpeechLine{Topic: lookBackTopic, Intent: "personal", Tone: "gentle"}, Words: b.lookBackWords(id, other, kind, at)}, true
}

func (b *Town) lookBackWords(id, other, kind string, at int64) string {
	when := b.phrase("feel-back-earlier", "earlier")
	if townDay(at) < townDay(b.now) {
		when = b.phrase("feel-back-yesterday", "yesterday")
	}
	return strings.ReplaceAll(b.pickWord("look_back_"+kind, fmt.Sprintf("look/%s/%s/%d", id, other, at)), "{when}", when)
}

// lookBack asks, and is answered as they are now, as when asking after
// someone (feel_back.go): a townsperson answers, the player chooses.
func (b *Town) lookBack(id, other string, c DialogueChoice) spatialEffect {
	kind, at, ok := b.lookSeen(id, other)
	if !ok {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	e := b.Entities[id]
	e.SeenChange = setDay(e.SeenChange, kind+"|"+other, -(at + 1)) // Asked: kept as asked until the next change seen.
	b.Entities[id] = e
	key := fmt.Sprintf("look/%s/%s/%d", id, other, at)
	words := b.lookBackWords(id, other, kind, at)
	if other == b.playerID() {
		p := b.Entities[other]
		p.Thread = &TalkThread{With: id, Kind: feelKind, Step: feelKind, Key: key, At: b.now}
		b.Entities[other] = p
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words})
		effect.entity = e
		return effect
	}
	reply, close := "feel_back_better", "feel_back_glad"
	if b.lookChange(other) == kind {
		reply, close = "feel_back_still", "feel_back_offer"
	}
	effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: b.pickWord(reply, key), ThreadOn: b.pickWord(close, key)})
	effect.entity = e
	return effect
}

func lookLine(line SpeechLine) bool {
	return line.Topic == lookBackTopic || strings.HasPrefix(line.Topic, lookNowTopic)
}

// validSeenChange checks the changes kept: a kind seen, in someone else.
func validSeenChange(b *Town, id string, seen map[string]int64) error {
	for k, at := range seen {
		kind, other, ok := strings.Cut(k, "|")
		if _, there := b.Entities[other]; !ok || !there || other == id || kind != "tired" && kind != "bruised" || at == 0 {
			return fmt.Errorf("invalid change noticed by %q", id)
		}
	}
	return nil
}
