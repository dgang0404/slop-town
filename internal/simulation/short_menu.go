// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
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
	if b == nil || !b.sized() || len(said) == 0 {
		return choices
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
	case thingIntent, likeIntent:
		return 0
	case condoleIntent, consoleIntent, apologyIntent, shortIntent:
		return 1
	case helpIntent, workIntent:
		return 2
	case mindIntent, breadIntent:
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
