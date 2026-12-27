// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"unicode"
)

// Everyday exchanges, step one: your words, their voice (owner decision,
// 8 December 2026; docs/plans/narration-engine.md). In a sized town:
//   - A greeting or a “what's new” question keeps the words the speaker used
//     (Said): “hi porter” says “Hi.”, and “what's up, porter?” asks “What's
//     up?”. A question is told as asked: You ask, “What's up?”.
//   - Small-talk replies come in the listener's voice: curt while irritated;
//     otherwise warm with someone they like, chattier when outgoing, briefer
//     when introverted, or plain, picked by a seeded draw among those that fit.
//     After a row between them, within the week it can be made up in, the
//     warm voice is gone: a prickly person is curt, and a warmer one stiff
//     (awkward, guarded), by a seeded draw where both fit (owner's read of
//     the talk printouts, 24 December 2026). The facts stay the same. Every voice is a catalog row (id~voice) a pack
//     can replace or leave out.

// The replies that come in a voice, and the voices each may have.
var (
	voicedReplies = []string{"reply-greet-known", "reply-no-news", "help-no", "check-in-fine"}
	replyVoices   = []string{"warm", "chatty", "brief"}
)

var everydayVoicePhraseIDs = func() []string {
	ids := []string{"dialogue-ask-reply", "dialogue-ask"}
	for id := range replyVariants {
		ids = append(ids, id)
	}
	slices.Sort(ids[2:])
	for _, id := range voicedReplies {
		for _, v := range append([]string{"curt", "stiff"}, replyVoices...) {
			ids = append(ids, id+"~"+v)
		}
	}
	return append(ids, "check-in-fine~flat", "reply-greet-known~flat") // Fine, or hello, on a dim day: the flat voices.
}()

const maxSaidLen = 32

// ownWords is what someone said in their own words, as a line: capitalized,
// with a question mark for a question. Only short everyday words are taken.
func ownWords(said string, question bool) string {
	said = strings.TrimSpace(said)
	if said == "" || len(said) > maxSaidLen || len(strings.Fields(said)) > 4 {
		return ""
	}
	for _, r := range said {
		if !unicode.IsLetter(r) && r != ' ' && r != '\'' && r != '’' {
			return ""
		}
	}
	r := []rune(said)
	r[0] = unicode.ToUpper(r[0])
	if question {
		return string(r) + "?"
	}
	return string(r) + "."
}

// saidAllowed is the Said a proposal may carry: a greeting's or news
// question's own words, in a sized town, if they're everyday words.
// Anything else is left unsaid.
func (b *Town) saidAllowed(args ActionArgs) string {
	if args.Speech.Intent == FreeIntent {
		return FreeWords(args.Said) // A free line's own words (free_lines.go).
	}
	if ownWords(args.Said, false) == "" || b.mayNotType(args.Said) != "" {
		return ""
	}
	if args.Speech == NewsLine || args.Speech == (SpeechLine{}) {
		return args.Said
	}
	return ""
}

// sayOwnWords puts the speaker's own words in place of the catalog line, for
// a greeting or a news question.
func (b *Town) sayOwnWords(effect *spatialEffect, line SpeechLine, said string) {
	if effect.kind != "actors_conversed" || said == "" {
		return
	}
	x := &effect.payload.Dialogue
	if x.Words == "" || x.Statement.Intent != "" && x.Statement != line {
		return
	}
	var words string
	switch {
	case line == greetingLine:
		words = ownWords(said, false)
	case line == NewsLine:
		words = ownWords(said, true)
	}
	if words == "" {
		return
	}
	b.retell(effect, func(x *Exchange) { x.Words = words })
}

// retell changes what was said in an effect's exchange, and its message to
// match: the quoted words, and “You ask” for a question.
func (b *Town) retell(effect *spatialEffect, change func(*Exchange)) {
	x := &effect.payload.Dialogue
	old := *x
	change(x)
	name := b.Entities[effect.payload.Target].Name
	if effect.message == b.dialogueMessage(old, name) {
		effect.message = b.dialogueMessage(*x, name)
		return
	}
	if x.Words != old.Words {
		effect.message = strings.Replace(effect.message, "“"+old.Words+"”", "“"+x.Words+"”", 1)
	}
	if x.Reply != old.Reply && old.Reply != "" {
		effect.message = strings.Replace(effect.message, "“"+old.Reply+"”", "“"+x.Reply+"”", 1)
	}
}

// askLineMessage tells a question as asked.
func (b *Town) askLineMessage(words string) string {
	return b.fillPhrase("dialogue-ask", "You ask, “"+words+"”", map[string]string{"words": words})
}

func (b *Town) askReplyMessage(name, words, reply string) string {
	fallback := "You ask, “" + words + "”\nThe " + name + " replies, “" + reply + "”"
	return b.fillPhrase("dialogue-ask-reply", fallback, map[string]string{"name": name, "words": words, "reply": reply})
}

// voiced is a small-talk reply in the speaker's voice towards the asker.
func (b *Town) voiced(id, plain, speaker, asker string, tick int64) string {
	words, _ := b.voicedAs(id, plain, speaker, asker, tick)
	return words
}

// coolToward reports whether someone holds the asker at arm's length: they
// don't trust them, or barely like them (as warnings.go reads it). They
// answer as after a row, curt or stiff by their warmth, never chatty or warm.
func (b *Town) coolToward(id, asker string) bool {
	a := b.Entities[id].Affection[asker]
	return b.distrusts(id, asker) || a > 0 && a <= 2
}

// voicedAs is the reply and the voice it came in ("plain" for the plain words).
func (b *Town) voicedAs(id, plain, speaker, asker string, tick int64) (string, string) {
	e := b.Entities[speaker]
	// Each voice has several wordings (variant.go), drawn for this turn.
	reworded := func(words, voice string) string {
		vid := id
		if voice != "plain" {
			vid += "~" + voice
		}
		which := b.variantID(vid, seededSample(b.Seed, "words/"+speaker+"/"+vid, uint64(tick)), func(v string) string { return replyVariants[v] })
		if which == vid && !roleSlot.MatchString(b.Phrases[vid]) {
			return words // As given: the plain words may be the topic's own.
		}
		return b.lineAt(which, replyVariants[which], nil, wordMoment{person: speaker, tick: tick, key: asker})
	}
	// Irritated by something else, someone keeps it off a person they're fond
	// of, unless they're prickly and at the end of their tether: a curt "Ah.
	// You." for someone at liking 9 read wrong (owner, 24 December 2026, from
	// the talk printouts). The irritation still shows, in fewer words.
	if e.Irritated > 0 && e.Affection[asker] >= fondLevel && !b.freshRow(speaker, asker) && (e.Warm >= traitMiddle || e.Irritated < maxFeeling) {
		if words := b.phrase(id+"~brief", ""); words != "" {
			return reworded(words, "brief"), "brief"
		}
		return reworded(plain, "plain"), "plain"
	}
	if e.Irritated > 0 {
		if words := b.phrase(id+"~curt", ""); words != "" {
			return reworded(words, "curt"), "curt"
		}
		return reworded(plain, "plain"), "plain"
	}
	type said struct{ words, voice string }
	if b.freshRow(speaker, asker) || b.coolToward(speaker, asker) {
		var choices []said
		if words := b.phrase(id+"~curt", ""); words != "" && e.Warm <= traitMiddle {
			choices = append(choices, said{words, "curt"})
		}
		if words := b.phrase(id+"~stiff", ""); words != "" && e.Warm >= traitMiddle {
			choices = append(choices, said{words, "stiff"})
		}
		if len(choices) == 0 {
			return reworded(plain, "plain"), "plain"
		}
		c := choices[seededSample(b.Seed, "voice/"+speaker+"/"+id, uint64(tick))%uint64(len(choices))]
		return reworded(c.words, c.voice), c.voice
	}
	// Below even but not low, someone says they're fine without the shine:
	// never "Doing well, thanks. Plenty to keep me going!" over a worried
	// face (owner, 24 December 2026, from the talk printouts).
	if e.Mood < 0 {
		if words := b.phrase(id+"~flat", ""); words != "" {
			return reworded(words, "flat"), "flat"
		}
	}
	choices := []said{{plain, "plain"}}
	for _, v := range replyVoices {
		fits := v == "warm" && b.likes(speaker, asker) && e.Mood >= 0 ||
			v == "chatty" && e.Outgoing >= outgoingLevel && e.Mood >= 0 || // No bubbling over below even ("Lovely to see you again!" at mood −2 read wrong: owner, 24 December 2026).
			v == "brief" && e.Outgoing > 0 && e.Outgoing <= introvertedLevel
		if words := b.phrase(id+"~"+v, ""); fits && words != "" && !b.mutedByGrief(speaker, v) { // grief_voice.go
			choices = append(choices, said{words, v})
		}
	}
	// One voice the speaker leans to, or the plain words, drawn for this turn.
	c := choices[seededSample(b.Seed, "voice/"+speaker+"/"+id, uint64(tick))%uint64(len(choices))]
	return reworded(c.words, c.voice), c.voice
}

// voiceReply puts a one-on-one small-talk reply in the listener's voice.
func (b *Town) voiceReply(x *Exchange, line SpeechLine, speaker, listener string) {
	swap := func(id, plain string) {
		if strings.HasPrefix(x.Reply, plain) {
			words, voice := b.voicedAs(id, plain, listener, speaker, b.now)
			x.Reply = words + x.Reply[len(plain):]
			x.Gesture = b.replyGesture(id, voice, listener, b.now) // reply_gestures.go
		}
	}
	switch {
	case line.Intent == "greet" && b.knowsGreeting(listener, speaker): // As the answer itself (dialogue.go).
		swap("reply-greet-known", b.greetKnownReply())
	case line.Intent == "ask" && (line.Topic == "news" || line.Topic == "sounds") && x.Reply == b.noMemoryReply(line.Topic):
		swap("reply-no-news", x.Reply)
	case line.Intent == helpIntent && x.Request == "":
		swap("help-no", b.phrase("help-no", "Not right now, thanks."))
	case x.Condition == doingFine:
		swap("check-in-fine", b.checkInReply(doingFine))
	}
}
