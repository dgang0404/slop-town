// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Conversation threads (docs/plans/follow-ups.md, part 4: deep as well as
// wide). A thread is four lines between two people: an opener, a reply,
// a line that leads on and a last word. The reply is warm or cool by the
// listener's nature and how they get on; the line that leads on asks more or
// lets it go, by the speaker's nature, or the player's choice; the last word
// follows from both. Each line's words come from a list whose words hold
// nested slots, and the thread keeps a list's word all through it, so the
// talk holds together. Townsfolk talk a thread through in one go; the player
// opens one and then chooses how to lead on.

const (
	threadTopic   = "thread/" // An opener: "thread/news". The intent is "personal", like other small talk.
	threadOnTopic = "thread-on/"
	threadTarget  = 10 // A warm reply, or asking more: a d20 check against this.
	threadFresh   = 10 // Minutes a thread the player opened stays open.
)

// TalkThread is a thread the player opened and hasn't led on from yet.
type TalkThread struct {
	With, Kind string
	Keep       map[string]string `json:",omitempty"`
	Warm       bool              `json:",omitempty"`
	At         int64
}

var threadIDs = []string{"thread-kinds"}

// threadLists are the word lists the threads draw on, for laterPhraseIDs.
func threadLists() []string {
	ids := []string{"words-thread_place", "words-thread_fixture", "words-thread_object", "words-thread_when", "words-thread_plan", "words-thread_old", "words-thread_news_thing"}
	for _, kind := range []string{"news", "plans", "remember"} {
		for _, part := range []string{"open", "reply_warm", "reply_cool", "on_curious", "on_shrug", "last_warm", "last_cool"} {
			ids = append(ids, "words-thread_"+kind+"_"+part)
		}
	}
	return ids
}

// ThreadOnLine is the player's line that asks more, offered first after
// they open a thread.
var ThreadOnLine = SpeechLine{Topic: threadOnTopic + "curious", Intent: "personal", Tone: "plain"}

func (b *Town) threadKinds() []string { return strings.Fields(b.Phrases["thread-kinds"]) }

// threadLine is a line of a thread: one word of its list, seeded on key,
// filled keeping the thread's words.
func (b *Town) threadLine(kind, part, key string, keep map[string]string) string {
	words := b.wordList("thread_" + kind + "_" + part)
	pick := words[seededSample(b.Seed, "thread/"+key+"/"+part, 0)%uint64(len(words))]
	return b.fillSlotsKeeping(pick, key+"/"+part, keep)
}

// threadKey is what a thread between two is seeded on: the two and the day.
func (b *Town) threadKey(id, other string) string {
	return fmt.Sprintf("%s/%s/%d", id, other, townDay(b.now))
}

// threadTalkLine reports whether a talk line is part of a thread.
func threadTalkLine(line SpeechLine) bool {
	return strings.HasPrefix(line.Topic, threadTopic) || strings.HasPrefix(line.Topic, threadOnTopic)
}

// threadOpener is the thread someone could open with another today, and
// the words they keep.
func (b *Town) threadOpener(id, other string) (string, string, map[string]string) {
	kinds := b.threadKinds()
	if len(kinds) == 0 {
		return "", "", nil
	}
	key := b.threadKey(id, other)
	kind := kinds[seededSample(b.Seed, "thread/kind/"+key, 0)%uint64(len(kinds))]
	keep := map[string]string{}
	return kind, b.threadLine(kind, "open", key, keep), keep
}

// threadChoices are the talk choices for threads: an opener, or after one
// the player opened, the two ways to lead on.
func (b *Town) threadChoices(id, other string) []DialogueChoice {
	if len(b.threadKinds()) == 0 || b.isChild(id) != b.isChild(other) || !b.knowsForTalk(id, other) {
		return nil
	}
	if t := b.Entities[id].Thread; t != nil && t.With == other && b.now-t.At <= threadFresh {
		key := b.threadKey(id, other)
		var choices []DialogueChoice
		for _, way := range []string{"curious", "shrug"} {
			keep := maps.Clone(t.Keep)
			choices = append(choices, DialogueChoice{Line: SpeechLine{Topic: threadOnTopic + way, Intent: "personal", Tone: "plain"}, Words: b.threadLine(t.Kind, "on_"+way, key, keep)})
		}
		return choices
	}
	kind, words, _ := b.threadOpener(id, other)
	if words == "" {
		return nil
	}
	return []DialogueChoice{{Line: SpeechLine{Topic: threadTopic + kind, Intent: "personal", Tone: "plain"}, Words: words}}
}

// warmReply is whether the listener answers warmly: by a check with their
// warmth, and how fond they are of the one talking.
func (b *Town) warmReply(listener, speaker string) bool {
	bonus := 0
	if b.fond(listener, speaker) {
		bonus = 3
	}
	return b.check("thread/warm/"+listener+"/"+speaker, uint64(b.now), threadTarget, modifier(b.Entities[listener].Warm), bonus)
}

// threadTalk is a thread: opened, answered, and for townsfolk talked through.
func (b *Town) threadTalk(id, other string, c DialogueChoice) spatialEffect {
	key := b.threadKey(id, other)
	if way, ok := strings.CutPrefix(c.Line.Topic, threadOnTopic); ok {
		e := b.Entities[id]
		t := e.Thread
		if t == nil || t.With != other {
			return b.socialEffect(id, other, Exchange{Statement: c.Line, Words: c.Words})
		}
		keep := maps.Clone(t.Keep)
		words := b.threadLine(t.Kind, "on_"+way, key, keep)
		last := b.threadLine(t.Kind, b.lastPart(way, t.Warm), key, keep)
		e.Thread = nil
		b.Entities[id] = e
		effect := b.socialEffect(id, other, Exchange{Statement: c.Line, Words: words, Reply: last})
		effect.entity = e
		return effect
	}
	kind, words, keep := b.threadOpener(id, other)
	warm := b.warmReply(other, id)
	part := "reply_cool"
	if warm {
		part = "reply_warm"
	}
	reply := b.threadLine(kind, part, key, keep)
	x := Exchange{Statement: SpeechLine{Topic: threadTopic + kind, Intent: "personal", Tone: "plain"}, Words: words, Reply: reply}
	e := b.Entities[id]
	if id == b.playerID() {
		e.Thread = &TalkThread{With: other, Kind: kind, Keep: keep, Warm: warm, At: b.now} // Theirs to lead on from.
	} else {
		way := "shrug"
		if warm && b.check("thread/on/"+id, uint64(b.now), threadTarget, modifier(e.Curious), modifier(e.Outgoing)) {
			way = "curious"
		}
		x.ThreadOn, x.ThreadLast = b.threadLine(kind, "on_"+way, key, keep), b.threadLine(kind, b.lastPart(way, warm), key, keep)
	}
	effect := b.socialEffect(id, other, x)
	effect.entity = e
	return effect
}

// lastPart is the last word's list: warm if they were warm and the talk
// led on, cool otherwise.
func (b *Town) lastPart(way string, warm bool) string {
	if way == "curious" && warm {
		return "last_warm"
	}
	return "last_cool"
}

func validTalkThread(b *Town, id string, t *TalkThread) error {
	if t == nil {
		return nil
	}
	if _, ok := b.Entities[t.With]; !ok || t.With == id || !slices.Contains(b.threadKinds(), t.Kind) || t.At < 0 {
		return fmt.Errorf("invalid conversation thread kept by %q", id)
	}
	return nil
}
