// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"strings"
)

// Refuse…, Change the subject… and End the talk… as acts of their own
// (docs/plans/rich-talk.md, the acts; the owner's test: someone choosing only
// from the menus must be able to say what they mean).
//   - Refuse… holds every no to something asked of you: an invitation, a
//     walk, a sorry not taken, an offer turned down. Each keeps its own
//     words and the answer it always had.
//   - Change the subject… is offered while a talk loop is under way,
//     except a goodbye: “Anyway. Enough about that.” The other takes it by
//     how the talk was going and their nature: glad of it if it was going
//     badly, a little put out if they were enjoying it. The loop ends there,
//     with what it leaves behind, as any loop's end does.
//   - End the talk… is the goodbye: the lingering goodbye between those
//     close (the bye loop), and a plain one for anyone, answered warmly or
//     coolly by how the other feels about the speaker. After it, the talk is
//     over (EndsTalk).
// The same rules hold for townsfolk: they change the subject of a loop
// going badly, and say goodbye to someone they've just been talking with.

const (
	changeMove    = "change"   // A loop's move that changes the subject (loops.go).
	endTalkTopic  = "end-talk" // The plain goodbye.
	endTalkRecent = 30         // Minutes since two last spoke for a townsperson to close the talk with a goodbye.
	changeTarget  = 13         // A townsperson's loop going badly: a d20 check against this, and they change the subject.
)

var talkActIDs = []string{"words-change_subject", "words-change_subject_glad", "words-change_subject_put_out", "words-change_subject_easy",
	"words-end_talk", "words-end_talk_warm", "words-end_talk_cool"}

// refuses reports whether a line is a no to something asked of the speaker.
func refuses(line SpeechLine) bool {
	switch {
	case line.Intent == "answer_bond":
		return line.Tone == "no"
	case line.Intent == hobbyNoIntent, line.Intent == showNoIntent:
		return true
	case line == WalkNoLine, line.Topic == loopTopic+"sorry-no":
		return true
	}
	return false
}

// endsTalk reports whether a line is a goodbye, under End the talk….
func endsTalk(line SpeechLine) bool {
	return line.Topic == endTalkTopic || strings.HasPrefix(line.Topic, loopTopic+"bye/")
}

// EndsTalk reports whether saying this line ends the talk: a goodbye said
// and done. A lingering goodbye between those close goes on until its end.
func EndsTalk(line SpeechLine) bool {
	return line.Topic == endTalkTopic || line.Topic == loopTopic+"bye/end"
}

// TalkOver reports whether the player's talk is over after this line of
// theirs: a goodbye said, or a long goodbye begun and cut short by the
// other's ("Ta-ra.").
func (b *Town) TalkOver(line SpeechLine) bool {
	if EndsTalk(line) {
		return true
	}
	return strings.HasPrefix(line.Topic, loopTopic+"bye/") && b.Entities[b.playerID()].Loop == nil
}

// changesSubject reports whether a line changes the subject of a loop.
func changesSubject(line SpeechLine) bool {
	return loopLine(line) && strings.HasSuffix(line.Topic, "/"+changeMove)
}

// changeChoice is changing the subject of a loop under way, if it may be.
func (b *Town) changeChoice(id string, l *TalkLoop) (DialogueChoice, bool) {
	if l == nil || l.Kind == "bye" || l.Kind == "row" && l.Turn == 0 || !b.hasWordList("change_subject") {
		return DialogueChoice{}, false // A row not yet had out can't be dodged before a word is said.
	}
	words := b.pickWord("change_subject", fmt.Sprintf("%s/%s/%d", id, l.Key, l.Turn))
	return DialogueChoice{Line: SpeechLine{Topic: loopTopic + l.Kind + "/" + changeMove, Intent: "personal", Tone: "plain"}, Words: words}, true
}

// changeReply is the other taking a change of subject: glad if the talk was
// going badly, put out if they were enjoying it and aren't warm, easy
// otherwise.
func (b *Town) changeReply(other string, l *TalkLoop) string {
	list := "change_subject_easy"
	switch {
	case l.Bad > l.Good:
		list = "change_subject_glad"
	case l.Good > l.Bad && b.Entities[other].Warm < traitMiddle:
		list = "change_subject_put_out"
	}
	if !b.hasWordList(list) {
		return ""
	}
	return b.pickWord(list, fmt.Sprintf("%s/%s/%d", other, l.Key, l.Turn))
}

// endTalkChoice is the plain goodbye. Townsfolk say it only to someone
// they've just been talking with: a goodbye is the end of something.
func (b *Town) endTalkChoice(id, other string) (DialogueChoice, bool) {
	if !b.hasWordList("end_talk") {
		return DialogueChoice{}, false
	}
	if id != b.playerID() {
		last, ok := b.Entities[id].SmallTalked[other]
		if !ok || b.now-last > endTalkRecent || b.now == last {
			return DialogueChoice{}, false
		}
	}
	words := b.pickWord("end_talk", fmt.Sprintf("%s/%s/%d", id, other, b.now/60))
	return DialogueChoice{Line: SpeechLine{Topic: endTalkTopic, Intent: "personal", Tone: "plain"}, Words: words}, true
}

// endTalk is the goodbye and its answer, warm from someone who likes the
// speaker, cool from anyone else.
func (b *Town) endTalk(id, other string, c DialogueChoice) spatialEffect {
	list := "end_talk_cool"
	if b.likes(other, id) || b.fond(other, id) {
		list = "end_talk_warm"
	}
	x := Exchange{Statement: c.Line, Words: c.Words}
	if b.hasWordList(list) {
		x.Reply = b.pickWord(list, fmt.Sprintf("%s/%s/%d", other, id, b.now/60))
	}
	return b.socialEffect(id, other, x)
}

// changesTack is whether a townsperson whose loop is going badly changes the
// subject rather than carrying on: the careful and the introverted sooner.
func (b *Town) changesTack(id string, l *TalkLoop, turn int) bool {
	e := b.Entities[id]
	return b.check("loop/change/"+l.Key, uint64(turn), changeTarget, modifier(e.Careful), -modifier(e.Outgoing))
}

// changeSubject is the player changing the subject of a loop: it ends there,
// with what it leaves behind.
func (b *Town) changeSubject(id, other string, c DialogueChoice) spatialEffect {
	e := b.Entities[id]
	l := *e.Loop
	x := Exchange{Statement: c.Line, Words: c.Words, Reply: b.changeReply(other, &l)}
	e.Loop = nil
	b.Entities[id] = e
	b.loopEnded(id, other, &l)
	effect := b.socialEffect(id, other, x)
	effect.entity = b.Entities[id]
	return effect
}

// greetedNow reports whether id greeted other in a talk still going: no
// goodbye since, and spoken to within the half hour. Their greeting lines
// wait until the next time (owner, 25 December 2026).
func (b *Town) greetedNow(id, other string) bool {
	r := b.Entities[id].Bonds[other]
	return r.Greeted > 0 && b.now-max(r.Greeted, r.LastTalk) <= endTalkRecent
}

// noteGreeted keeps a greeting until the talk ends, by either's goodbye.
func (b *Town) noteGreeted(event Event) {
	x := event.Payload.Dialogue
	id, other := event.ActorID, event.Payload.Target
	if other == "" || b.Entities[other].Kind != Actor {
		return
	}
	switch {
	case x.Statement.Intent == "greet":
		b.changeBond(id, other, func(r *Bond) { r.Greeted = event.Tick })
	case EndsTalk(x.Statement) || strings.HasPrefix(x.Statement.Topic, loopTopic+"bye/"):
		for _, p := range [][2]string{{id, other}, {other, id}} {
			if b.Entities[p[0]].Bonds[p[1]].Greeted > 0 {
				b.changeBond(p[0], p[1], func(r *Bond) { r.Greeted = 0 })
			}
		}
	}
}
