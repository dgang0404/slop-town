// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
)

// Talk in a private evening, for a pack that brings the words: asking what
// the other likes and saying what you like, a word of praise, and a laugh
// when it goes clumsy. None of it moves the evening on. Each grown-up has
// something they like best, kept from their seed; it orders what they reach
// for first, warms the answer when it's offered, and, once said, is in what
// the next step tells. The same lines are the player's and the townsfolk's.
// Nothing here is in the base game: without the pack's lists there's none of
// it.

const (
	closeLikeAsk  = "like-ask"
	closeLikeTell = "like-tell"
	closePraise   = "praise"
	closeLaugh    = "laugh"

	closeTalkTarget = 11 // The number to beat for townsfolk to say a word between steps rather than go on.
	pillowWithin    = 90 // Minutes after an evening ends that the two may lie and talk.
)

// closeTalkTopic reports whether a close line is talk, not a step.
func closeTalkTopic(topic string) bool {
	return slices.Contains([]string{closeLikeAsk, closeLikeTell, closePraise, closeLaugh, closeFoundEasy, closeFoundKeen, touchSelf, touchWatch, touchBoth, touchHelp}, topic)
}

// closeSaid reports whether id has said this in the evening.
func (s *CloseScene) closeSaid(id, topic string) bool {
	return slices.Contains(s.Said, id+"/"+topic)
}

// closeKnownAt is the step at which id's like was told to the other, or -1.
func (s *CloseScene) closeKnownAt(id string) int {
	for _, k := range s.Known {
		if who, step, ok := strings.Cut(k, "@"); ok && who == id {
			var n int
			fmt.Sscan(step, &n)
			return n
		}
	}
	return -1
}

func (b *Town) closeTalkKey(s *CloseScene, id, topic string) string {
	return fmt.Sprintf("close/%s/%s/%s/%d/%d", topic, s.A, s.Z, s.Tick, len(s.Said)) + "/" + id
}

// closeTalkLines are the evening's talk on offer to the speaker now.
func (b *Town) closeTalkLines(speaker, listener string) []DialogueChoice {
	s := b.closeOf(speaker, listener)
	if s == nil {
		return nil
	}
	out := b.closeFoundLines(speaker, listener) // close_found.go
	if b.closeLikeOf(speaker) == "" {
		return out
	}
	add := func(topic, list string) {
		if s.closeSaid(speaker, topic) || !b.hasWordList(list) {
			return
		}
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: topic, Intent: closeIntent, Tone: "plain"}, Words: b.closeSpeechWords(speaker, listener, b.pickWord(list, b.closeTalkKey(s, speaker, topic)))})
	}
	// An answer given freely counts just as much as an answer to a question.
	if s.closeKnownAt(listener) < 0 {
		add(closeLikeAsk, "cl_like_ask")
	}
	if s.closeKnownAt(speaker) < 0 {
		add(closeLikeTell, "cl_tell_"+b.closeLikeOf(speaker))
	}
	add(closePraise, "cl_praise")
	if s.Step >= 1 {
		add(closeLaugh, "cl_laugh")
	}
	return out
}

// closeTalkReply is the other's answer, in their own nature: what they like
// told boldly or quietly, and asked back if they don't know yours.
func (b *Town) closeTalkReply(listener, speaker, topic string) string {
	s := b.closeOf(speaker, listener)
	if s == nil {
		return ""
	}
	e := b.Entities[listener]
	voiced := func(list string, shadow bool) string {
		if shadow {
			if side := b.closeShadowSide(listener, speaker); side != "" && b.hasWordList(list+"_"+side) {
				list += "_" + side // A showing shadow side, beyond quiet and bold (close_shadow.go).
				return b.closeSpeechWords(listener, speaker, b.pickWord(list, b.closeTalkKey(s, listener, topic)))
			}
		}
		switch {
		case e.Outgoing <= introvertedLevel && b.hasWordList(list+"_quiet"):
			list += "_quiet"
		case e.Outgoing >= outgoingLevel && b.hasWordList(list+"_bold"):
			list += "_bold"
		}
		return b.closeSpeechWords(listener, speaker, b.pickWord(list, b.closeTalkKey(s, listener, topic)))
	}
	switch topic {
	case closeLikeAsk:
		reply := voiced("cl_like_say_"+b.closeLikeOf(listener), false) // What they like, not a shadow line in its place.
		if s.closeKnownAt(speaker) < 0 && !s.closeSaid(listener, closeLikeAsk) && b.hasWordList("cl_and_you") {
			reply += " " + b.pickWord("cl_and_you", b.closeTalkKey(s, listener, "and-you"))
		}
		return reply
	case closeLikeTell:
		if b.closeLikeOf(listener) == b.closeLikeOf(speaker) && b.hasWordList("cl_tell_same") {
			return b.pickWord("cl_tell_same", b.closeTalkKey(s, listener, topic))
		}
		return voiced("cl_tell_back", false)
	case closePraise:
		return voiced("cl_praise_back", true)
	case closeLaugh:
		return voiced("cl_laugh_back", true)
	case closeFoundEasy, closeFoundKeen:
		return voiced("cl_found_back", false)
	}
	return ""
}

// closeTalkFirst orders the evening's steps by what the speaker likes best:
// someone who likes it slow reaches for slow first, someone who likes to
// lead for the full ask.
func (b *Town) closeTalkFirst(speaker string, choices []DialogueChoice) []DialogueChoice {
	first := map[string]string{"slow": "slow", "lead": "full"}[b.closeLikeOf(speaker)]
	if i := slices.IndexFunc(choices, func(c DialogueChoice) bool { return c.Line.Topic == first }); i > 0 {
		c := choices[i]
		choices = append(slices.Delete(slices.Clone(choices), i, i+1), DialogueChoice{})
		copy(choices[1:], choices[:len(choices)-1])
		choices[0] = c
	}
	return choices
}

// closeKeenBack is a keener answer to a step the listener likes best, if
// the pack has one: slow to one who likes slow, being led to one who likes
// to be led.
func (b *Town) closeKeenBack(listener, speaker, topic string) string {
	if b.playAgreed(speaker, listener) {
		return "" // Agreed play has its own answers, fitted to the kind of play.
	}
	like := b.closeLikeOf(listener)
	if like == "" || map[string]string{"slow": "slow", "led": "full"}[like] != topic {
		return ""
	}
	if s := b.closeOf(speaker, listener); s != nil && b.hasWordList("cl_keen_"+like) {
		return b.closeSpeechWords(listener, speaker, b.pickWord("cl_keen_"+like, b.closeTalkKey(s, listener, "keen")))
	}
	return ""
}

// closeLikeTold is what the step tells of a like said at this step, so the
// evening goes the way the other asked. Body slots are filled, so a line
// can say how ready they are without guessing the body.
func (b *Town) closeLikeTold(s *CloseScene, speaker, listener string) string {
	var told []string
	for _, id := range []string{s.A, s.Z} {
		list := "cl_told_like_" + b.closeLikeOf(id) // Theirs, told of them.
		if id == b.playerID() {
			list = "cl_told_mine_" + b.closeLikeOf(id) // Yours, done for you.
		}
		if s.closeKnownAt(id) != s.Step || !b.hasWordList(list) {
			continue
		}
		if like := b.closeLikeOf(id); (like == "hold" || like == "try") && s.Step < 4 {
			continue // Holding belongs at the harder step and at coming, not while undressing.
		}
		if len(told) > 0 && b.closeLikeOf(s.A) == b.closeLikeOf(s.Z) {
			break // Liking the same, it's told once.
		}
		told = append(told, b.closeWords(speaker, listener, b.pickWord(list, b.closeTalkKey(s, id, "told"))))
	}
	if len(told) == 0 {
		return ""
	}
	return capitalize(strings.Join(told, " "))
}

// noteCloseTalk keeps what was said in the evening: a like told is known
// from this step, and praise pleases.
func (b *Town) noteCloseTalk(a, z, topic string) {
	if b.closeOf(a, z) == nil {
		return
	}
	b.Closes = slices.Clone(b.Closes) // A staged town shares the list (coordinator.go).
	s := b.closeOf(a, z)
	s.Said = append(slices.Clone(s.Said), a+"/"+topic)
	knew := func(id string) {
		if s.closeKnownAt(id) < 0 {
			s.Known = append(slices.Clone(s.Known), fmt.Sprintf("%s@%d", id, s.Step))
		}
	}
	switch topic {
	case closeLikeAsk:
		knew(z) // They said what they like.
	case closeLikeTell:
		knew(a)
	case closePraise, closeFoundEasy, closeFoundKeen:
		e := b.Entities[z]
		b.gladden(z, &e)
		b.Entities[z] = e
	}
}

// pillowTime reports whether two may talk lying close: their evening ended
// well or awkwardly within the hour and a half, not stopped or flat, and
// they're still together.
func (b *Town) pillowTime(id, other string) bool {
	r, o := b.Entities[id].Bonds[other], b.Entities[other].Bonds[id]
	if !b.closeCompany() || r.CloseAt == 0 || r.CloseAt != o.CloseAt || b.now-r.CloseAt > pillowWithin {
		return false
	}
	return r.CloseWent == "close" || r.CloseWent == "awkward"
}
