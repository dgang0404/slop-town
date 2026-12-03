// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// Ways of talking (docs/plans/inner-life.md, step 2). Some things are said
// only by people of a certain nature, and each has its own effect, so a
// person's nature shows in how they talk without being announced:
//   - Console (Warm 7 or more): to someone whose embarrassment or irritation
//     shows on their face. It eases the feeling a step, embarrassment first,
//     and the one consoled warms to the one who consoled them. At the bakery
//     table, a warm resident consoles the other this way.
//   - Speak plainly (Warm 3 or less): a prickly person's own accounts come
//     out blunt, “To be plain with you, I saw …”. A prickly person never makes
//     anything up, and a careful listener (Careful 7 or more) trusts them a
//     step for it.
//   - Draw someone out (Curious 7 or more): “What else have you noticed?” The
//     listener tells the next thing they saw, after the one they'd tell first.
//   - Keep it short (Outgoing 3 or less): “I won't keep you. Take care.” It
//     costs the listener none of their patience for people.
//
// The same rules hold for the player, whose nature starts in the middle, so
// these open to them only as their nature moves to an end.
const (
	waysVersion = 84

	consoleIntent = "console"
	shortIntent   = "keep_short"
	moreNewsTopic = "news_more"

	consoleWords  = "Don't be hard on yourself. It happens to everyone."
	consoleReply  = "Thank you. That helps."
	moreNewsWords = "What else have you noticed?"
	shortWords    = "I won't keep you. Take care."
	shortReply    = "You too."
	plainPrefix   = "To be plain with you, "
)

// The lines.
var (
	ConsoleLine  = SpeechLine{Topic: "feelings", Intent: consoleIntent, Tone: "warm"}
	MoreNewsLine = SpeechLine{Topic: moreNewsTopic, Intent: "ask", Tone: "curious"}
	ShortLine    = SpeechLine{Topic: "farewell", Intent: shortIntent, Tone: "plain"}
)

func (b *Bakery) hasWays() bool { return b.ContentVersion >= waysVersion }

// canConsole reports whether a warm speaker can see something to console in the listener.
func (b *Bakery) canConsole(speaker, listener string) bool {
	e := b.Entities[listener]
	return b.hasWays() && speaker != listener && b.warm(speaker) && (e.Embarrassed > 0 || e.Irritated > 0) && b.sceneExpression(listener, e) != ""
}

// wayLines are the lines this speaker's nature opens with this listener.
func (b *Bakery) wayLines(speaker, listener string) []DialogueChoice {
	if !b.hasWays() {
		return nil
	}
	var lines []DialogueChoice
	if b.canConsole(speaker, listener) {
		lines = append(lines, DialogueChoice{ConsoleLine, consoleWords})
	}
	if b.curious(speaker) {
		lines = append(lines, DialogueChoice{MoreNewsLine, moreNewsWords})
	}
	if o := b.Entities[speaker].Outgoing; o > 0 && o <= introvertedLevel {
		lines = append(lines, DialogueChoice{ShortLine, shortWords})
	}
	return lines
}

// plainly is how a speaker puts their own account: bluntly, if prickly.
func (b *Bakery) plainly(speaker, words string) string {
	if !b.hasWays() || !b.prickly(speaker) || words == "" {
		return words
	}
	if !strings.HasPrefix(words, "I ") {
		words = lowerFirst(words) // “I saw …” keeps its capital.
	}
	return plainPrefix + words
}

// console eases the listener's strongest showing feeling a step, and they
// warm to whoever consoled them.
func (b *Bakery) console(event Event) {
	if !event.Payload.Dialogue.Consoled {
		return
	}
	id := event.Payload.Target
	e := b.Entities[id]
	switch {
	case e.Embarrassed > 0:
		if e.Embarrassed--; e.Embarrassed == 0 {
			e.EmbarrassedFade = 0
		}
	case e.Irritated > 0:
		if e.Irritated--; e.Irritated == 0 {
			e.IrritatedFade = 0
		}
	}
	b.Entities[id] = e
	b.warmTo(id, event.ActorID)
}

// plainTrust is a careful listener trusting a prickly person's plain account.
func (b *Bakery) plainTrust(event Event) {
	x := event.Payload.Dialogue
	if b.hasWays() && x.Statement.Intent == "share" && b.prickly(event.ActorID) && b.careful(event.Payload.Target) {
		b.trustMore(event.Payload.Target, event.ActorID)
	}
}

// residentConsoles is the table's warm resident consoling the other, if
// either can. It reports who speaks.
func (b *Bakery) residentConsoles(first, second string) (speaker, listener string, ok bool) {
	switch {
	case b.canConsole(first, second):
		return first, second, true
	case b.canConsole(second, first):
		return second, first, true
	}
	return "", "", false
}
