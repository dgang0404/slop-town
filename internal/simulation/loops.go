// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Conversation loops (docs/plans/follow-ups.md, part 4, "Where else talk
// goes round"). A loop is talk that goes round, a turn at a time, until one
// of the two ends it: the opener says something, the other answers, and
// round again. The first is a heart-to-heart between two close people.
//   - Each turn the opener chooses a move: share what's on their mind, ask
//     how the other really is, reassure them, or end it.
//   - The other answers open or guarded, by a d20 check with their warmth,
//     how fond they are, and how deep the talk has gone. Guarded twice and
//     they end it themselves.
//   - The words come from lists with nested slots, and the talk's keep
//     holds what's on each one's mind steady all through it.
//   - A talk that went deep leaves both a little closer.
//   - The player chooses their turns; townsfolk talk one through in one go,
//     choosing their moves by their nature.

const (
	loopTopic  = "loop/"
	loopMost   = 4  // Turns a loop goes round at most, besides opening and ending.
	loopTarget = 11 // An open answer: a d20 check against this.
	loopDeep   = 2  // Open answers that make a talk deep enough to bring two closer.
)

var heartMoves = []string{"share", "ask", "reassure", "end"}

var loopIDs = []string{"words-h2h_worry", "words-h2h_own_worry", "words-h2h_open", "words-h2h_open_yes", "words-h2h_open_no",
	"words-h2h_share", "words-h2h_share_open", "words-h2h_share_guarded", "words-h2h_ask", "words-h2h_ask_open", "words-h2h_ask_guarded",
	"words-h2h_reassure", "words-h2h_reassure_open", "words-h2h_reassure_guarded", "words-h2h_end", "words-h2h_end_back", "words-h2h_closes"}

// TalkLoop is a loop the player is in, with whom, and how it has gone.
type TalkLoop struct {
	With, Kind, Key string
	Keep            map[string]string `json:",omitempty"`
	Turn, Depth     int               `json:",omitempty"`
	Guarded         int               `json:",omitempty"`
	At              int64
}

// HeartShareLine is the player's first move in a heart-to-heart, offered
// first after it opens.
var HeartShareLine = SpeechLine{Topic: loopTopic + "heart/share", Intent: "personal", Tone: "gentle"}

func loopLine(line SpeechLine) bool { return strings.HasPrefix(line.Topic, loopTopic) }

// close are two people close enough for a heart-to-heart.
func (b *Town) closeEnough(id, other string) bool {
	if b.isChild(id) != b.isChild(other) && !b.isFamily(id, other) {
		return false
	}
	return b.fond(id, other) || b.isFamily(id, other)
}

// loopWords are a line of a loop, one of its list's words, seeded on the
// talk and the turn, keeping the talk's words. A line once said isn't said
// again in the same talk while its list has others.
func (b *Town) loopWords(list, key string, turn int, keep map[string]string) string {
	words := b.wordList(list)
	n := int(seededSample(b.Seed, "loop/"+key+"/"+list, uint64(turn)) % uint64(len(words)))
	for range words {
		if _, said := keep[saidMark(list, n)]; !said {
			break
		}
		n = (n + 1) % len(words)
	}
	keep[saidMark(list, n)] = ""
	return b.fillSlotsKeeping(words[n], fmt.Sprintf("%s/%s/%d", key, list, turn), keep)
}

// usedUp reports whether every line of a list has been said in this talk.
func (b *Town) usedUp(list string, keep map[string]string) bool {
	for n := range b.wordList(list) {
		if _, said := keep[saidMark(list, n)]; !said {
			return false
		}
	}
	return true
}

// saidMark marks a line of a list as said in a talk, in its keep. Its
// leading "!" can't be a list's name, so it never fills a slot.
func saidMark(list string, n int) string { return fmt.Sprintf("!%s/%d", list, n) }

// heartChoices are the player's talk choices for a heart-to-heart: to open
// one, or their moves in one under way.
func (b *Town) heartChoices(id, other string) []DialogueChoice {
	if !b.closeEnough(id, other) {
		return nil
	}
	l := b.Entities[id].Loop
	if l == nil || l.With != other || b.now-l.At > threadFresh {
		key := fmt.Sprintf("heart/%s/%s/%d", id, other, townDay(b.now))
		return []DialogueChoice{{Line: SpeechLine{Topic: loopTopic + "heart/open", Intent: "personal", Tone: "gentle"}, Words: b.loopWords("h2h_open", key, 0, map[string]string{})}}
	}
	var choices []DialogueChoice
	for _, move := range heartMoves {
		if move != "end" && (l.Turn >= loopMost || b.usedUp("h2h_"+move, l.Keep)) {
			continue // It has gone round enough, or there's nothing more of that to say.
		}
		choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: loopTopic + "heart/" + move, Intent: "personal", Tone: "gentle"}, Words: b.loopWords("h2h_"+move, l.Key, l.Turn, maps.Clone(l.Keep))})
	}
	return choices
}

// opensUp is whether the other answers openly this turn.
func (b *Town) opensUp(other, id, key string, turn, depth int) bool {
	bonus := depth
	if b.fond(other, id) {
		bonus += 3
	}
	if b.feelsLow(b.Entities[other]) {
		bonus -= 2
	}
	return b.check("loop/open/"+key, uint64(turn), loopTarget, modifier(b.Entities[other].Warm), bonus)
}

// heartRound is one turn of a heart-to-heart: the opener's line and the
// other's answer, and how the talk stands after it. done is true when it's
// over, by the opener's end or the other's.
func (b *Town) heartRound(id, other string, l *TalkLoop, move string) (words, reply string, done bool) {
	words = b.loopWords("h2h_"+move, l.Key, l.Turn, l.Keep)
	if move == "end" {
		return words, b.loopWords("h2h_end_back", l.Key, l.Turn, l.Keep), true
	}
	if b.opensUp(other, id, l.Key, l.Turn, l.Depth) {
		l.Depth++
		reply = b.loopWords("h2h_"+move+"_open", l.Key, l.Turn, l.Keep)
	} else {
		l.Guarded++
		reply = b.loopWords("h2h_"+move+"_guarded", l.Key, l.Turn, l.Keep)
		if l.Guarded >= 2 {
			reply += " " + b.loopWords("h2h_closes", l.Key, l.Turn, l.Keep)
			done = true
		}
	}
	l.Turn++
	return words, reply, done
}

// heartEnded closes a heart-to-heart: deep enough, and both are a little
// closer for it.
func (b *Town) heartEnded(id, other string, l *TalkLoop) {
	if l.Depth >= loopDeep {
		b.warmTo(id, other)
		b.warmTo(other, id)
	}
}

// heartTalk is a heart-to-heart: the player's turn, or townsfolk talking
// one through.
func (b *Town) heartTalk(id, other string, c DialogueChoice) spatialEffect {
	move := strings.TrimPrefix(c.Line.Topic, loopTopic+"heart/")
	e := b.Entities[id]
	if move == "open" {
		key := fmt.Sprintf("heart/%s/%s/%d", id, other, townDay(b.now))
		l := &TalkLoop{With: other, Kind: "heart", Key: key, Keep: map[string]string{}, At: b.now}
		words := b.loopWords("h2h_open", key, 0, l.Keep)
		if !b.opensUp(other, id, key, 0, 0) {
			e.Loop = nil
			b.Entities[id] = e
			effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: b.loopWords("h2h_open_no", key, 0, l.Keep)})
			effect.entity = e
			return effect
		}
		x := Exchange{Statement: c.Line, Words: words, Reply: b.loopWords("h2h_open_yes", key, 0, l.Keep)}
		if id == b.playerID() {
			e.Loop = l
		} else {
			b.heartThrough(id, other, l, &x) // Townsfolk talk it through.
		}
		b.Entities[id] = e
		effect := b.socialEffect(id, other, x)
		effect.entity = b.Entities[id]
		return effect
	}
	l := e.Loop
	if l == nil || l.With != other || !slices.Contains(heartMoves, move) {
		return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
	}
	next := *l
	next.Keep = maps.Clone(l.Keep)
	words, reply, done := b.heartRound(id, other, &next, move)
	next.At = b.now
	if done {
		e.Loop = nil
		b.Entities[id] = e
		b.heartEnded(id, other, &next)
		e = b.Entities[id]
	} else {
		e.Loop = &next
		b.Entities[id] = e
	}
	effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: reply})
	effect.entity = e
	return effect
}

// heartThrough is townsfolk talking a heart-to-heart through: moves by the
// opener's nature, a seeded number of turns, each line in the exchange's
// loop.
func (b *Town) heartThrough(id, other string, l *TalkLoop, x *Exchange) {
	o := b.Entities[id]
	turns := b.numberOf(id, seededNumber{"heart turns", 2, loopMost})
	for i := 0; i < turns; i++ {
		move := "share"
		switch pick := seededSample(b.Seed, "loop/move/"+l.Key, uint64(i)) % 3; {
		case i == 0 && o.Outgoing < traitMiddle && pick != 0:
			move = "ask" // The introverted often ask first.
		case i > 0 && pick == 1:
			move = "ask"
		case i > 0 && pick == 2 && o.Warm >= traitMiddle:
			move = "reassure"
		}
		for _, m := range []string{move, "share", "ask", "reassure"} {
			if !b.usedUp("h2h_"+m, l.Keep) {
				move = m
				break
			}
		}
		if b.usedUp("h2h_"+move, l.Keep) {
			break // Said all they have to say.
		}
		words, reply, done := b.heartRound(id, other, l, move)
		x.Loop[2*i], x.Loop[2*i+1] = words, reply
		if done {
			b.heartEnded(id, other, l)
			return
		}
	}
	words, reply, _ := b.heartRound(id, other, l, "end")
	i := 0
	for i < len(x.Loop) && x.Loop[i] != "" {
		i += 2
	}
	x.Loop[i], x.Loop[i+1] = words, reply
	b.heartEnded(id, other, l)
}

func validTalkLoop(b *Town, id string, l *TalkLoop) error {
	if l == nil {
		return nil
	}
	if _, ok := b.Entities[l.With]; !ok || l.With == id || l.Kind != "heart" || l.Key == "" || l.Turn < 0 || l.Turn > loopMost || l.Depth < 0 || l.Guarded < 0 || l.Guarded > 1 || l.At < 0 {
		return fmt.Errorf("invalid conversation loop kept by %q", id)
	}
	return nil
}
