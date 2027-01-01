// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
	"strings"
)

// Everyday exchanges, step three: a short menu after small talk (owner
// decision, 8 December 2026). In a sized town, once something has been
// said, what to say next is the few lines that fit best, not every line:
// first a follow-up to what was just told, then anything about something
// particular (an account, a check-in, a loss), then the offers (help, a hand
// at work), then how they are or what's on their mind, then what they've seen
// or heard. A greeting, the address and number lines, and telling someone
// what passed between the two of you wait for the full list, and nothing
// already said in this conversation comes back. The rest are
// still there by talking to them again.
const shortMenuSize = 3

// ShortChoices is the short list of what to say next, given what has already
// been said in this conversation, in the full list's order.
func (b *Town) ShortChoices(speaker, listener string, choices []DialogueChoice, said []SpeechLine) []DialogueChoice {
	if b == nil || len(said) == 0 {
		return choices
	}
	if same := b.sameAct(choices, said); len(same) > 0 {
		return same
	}
	type ranked struct {
		at, rank int
	}
	var keep []ranked
	for i, c := range choices {
		if c.Group != "" {
			continue // A submenu's lines stay on the full menu (dialogue.go).
		}
		if rank := shortRank(c.Line); rank >= 0 && !slices.Contains(said, c.Line) && !b.betweenUs(speaker, listener, c.Line) {
			keep = append(keep, ranked{i, rank})
		}
	}
	slices.SortStableFunc(keep, func(x, y ranked) int { return cmp.Compare(x.rank, y.rank) })
	keep = keep[:min(len(keep), shortMenuSize)]
	slices.SortFunc(keep, func(x, y ranked) int { return cmp.Compare(x.at, y.at) })
	short := make([]DialogueChoice, len(keep))
	for i, k := range keep {
		short[i] = choices[k.at]
	}
	return short
}

// shortRank orders lines for the short menu, lowest first; -1 leaves one out.
func shortRank(line SpeechLine) int {
	switch line.Intent {
	case thingIntent, likeIntent, brokeSorryIntent, brokePayIntent:
		return 0
	case condoleIntent, consoleIntent, apologyIntent, shortIntent:
		return 1
	case helpIntent, workIntent:
		return 2
	case mindIntent, goodsIntent:
		return 3
	case "greet", eggIntent, "ask_number", "offer_number", "ask_address", "offer_address":
		return -1
	}
	switch {
	case line == checkInQuestion:
		return 3
	case line.Source != 0:
		return 1
	case line.Intent == "ask":
		return 4
	}
	return 5
}

// betweenUs reports whether a line tells the listener about something that
// passed between the two of them.
func (b *Town) betweenUs(speaker, listener string, line SpeechLine) bool {
	if line.Intent != "share" && line.Intent != "relay" {
		return false
	}
	fact, ok := b.entryAt(speaker, line.Source)
	return ok && !fact.Overheard && (fact.Subject == listener || fact.Target == listener)
}

// stayActs are the light talk that keeps going: after a line of chat, a
// joke or a tease, what comes next is more of the same, the act's whole
// submenu, until something else is chosen from the full menu (owner, 25
// December 2026: "once you are chatting you should stay chatting").
var stayActs = []string{"chat", "joke"}

// sameAct is the rest of the act the last line was from, if it's light
// talk and there's more of it: a story or a flirt under way goes on there.
func (b *Town) sameAct(choices []DialogueChoice, said []SpeechLine) []DialogueChoice {
	act := b.actOf(said[len(said)-1]).key
	if !slices.Contains(stayActs, act) {
		return nil
	}
	var same []DialogueChoice
	for _, c := range choices {
		if c.Group == "" && b.actOf(c.Line).key == act && !slices.Contains(said, c.Line) {
			same = append(same, c)
		}
	}
	return same
}

// questionKey keeps the evidence, subject and addressee. Delivery and words
// chosen carefully don't turn a question into a new one. Other speech can
// use tone to mean yes or no, so only normalise the editable questions.
func questionKey(line SpeechLine) SpeechLine {
	if slices.Contains(deliveries, line.Tone) {
		line.Words = ""
		for _, base := range []SpeechLine{checkInQuestion, NewsLine, HelpLine, MindLine, WorkLine} {
			if line.Intent == base.Intent && line.Topic == base.Topic {
				line.Tone = base.Tone
				break
			}
		}
	}
	return line
}

// A live invitation needs both answers in reach. Keep all the ways of
// continuing a story together, even when the same move now has new words.
func (b *Town) directReply(line SpeechLine) bool {
	switch b.actOf(line).key {
	case "answer", "refuse":
		return true
	}
	if threadTalkLine(line) {
		return !strings.HasPrefix(line.Topic, threadTopic) && !strings.HasPrefix(line.Topic, threadBackTopic)
	}
	return loopLine(line) && !strings.HasSuffix(line.Topic, "/open") && !owedLine(line) && line.Topic != loopTopic+"sorry"
}

// ConversationChoices separates direct replies, other subjects and questions
// asked during this exchange. It never creates a line the town didn't offer.
func (b *Town) ConversationChoices(speaker, listener string, choices []DialogueChoice, said []SpeechLine) (direct, other, asked []DialogueChoice) {
	if b == nil {
		return nil, choices, nil
	}
	used := map[SpeechLine]bool{}
	for _, line := range said {
		key := questionKey(line)
		if b.actOf(key).key == "ask" || toneTopic(key) != "" || key.Intent == likeIntent || (key.Intent == "personal" && key.Topic == "review") {
			used[key] = true
		}
	}
	var last SpeechLine
	if len(said) > 0 {
		last = questionKey(said[len(said)-1])
	}
	var fresh []DialogueChoice
	for _, c := range choices {
		line := c.Line
		// Keep a roomful of expressions from crowding out other news.
		// A short caption doesn't change what the speaker actually says.
		if line.Intent == "share" && line.Source != 0 && c.Label == "" {
			if words, ok := strings.CutPrefix(c.Words, plainPrefix); ok && words != "" {
				c.Label = capitalize(words)
			}
			if note, ok := b.entryAt(speaker, line.Source); ok && note.Expression != "" && (c.Group == "" || c.Group == b.phrase("talk-tell-about", "Tell them about…")) {
				c.Group = "Expressions I noticed…"
			}
		}
		switch {
		case used[questionKey(line)]:
			asked = append(asked, c)
		case b.directReply(line),
			line == MoreNewsLine && last == NewsLine,
			line.Intent == closeIntent && line.Topic == closeLikeTell && last.Intent == closeIntent && last.Topic == closeLikeAsk && b.hasWordList("cl_and_you"):
			c.Group = ""
			direct = append(direct, c)
		default:
			if c.Group == "" {
				switch {
				case bornAskLine(line):
					c.Group = "Age and birthday…"
				case opinionAskLine(line):
					c.Group = "Life in town…"
				}
			}
			fresh = append(fresh, c)
		}
	}
	if len(said) > 0 && len(direct) == 0 {
		best := b.ShortChoices(speaker, listener, fresh, said)
		slices.SortStableFunc(best, func(a, b DialogueChoice) int { return cmp.Compare(shortRank(a.Line), shortRank(b.Line)) })
		direct = best[:min(len(best), shortMenuSize)]
		fresh = slices.DeleteFunc(fresh, func(c DialogueChoice) bool { return slices.Contains(direct, c) })
	}
	chat := 0
	for _, c := range b.OpeningChoices(fresh) {
		if c.Group == "" {
			chat++
			if len(said) > 0 || len(direct) > 0 || chat > shortMenuSize {
				c.Group = b.actLabel(b.actOf(c.Line))
			}
		}
		// Once talking, leave the current exchange and the way out in
		// reach. Keep less immediate acts in their usual order together.
		if len(said) > 0 || len(direct) > 0 {
			switch b.actOf(c.Line).key {
			case "ask", "tell", "chat", "end", "change":
			default:
				c.Group = "More topics…" + GroupStep + c.Group
			}
		}
		other = append(other, c)
	}
	return direct, other, asked
}
