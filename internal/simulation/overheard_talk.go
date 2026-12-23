// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Talk overheard (docs/plans/rich-talk.md, "a busier town", piece 3; owner,
// 22 December 2026: more said aloud, to overhear). When two others talk
// within earshot, whoever is near hears their words, as anyone standing there
// would: "Kai Tanaka says to Ana Shah, “I saw Lina Brown catch a bug.” Ana
// Shah answers, “Good to know.”" A table's own talk and a check-in keep their
// own ways (aside.go, notebook.go). At most overheardMost exchanges a turn,
// so a crowd doesn't drown the turn.

const overheardMost = 2 // Exchanges overheard told in one turn.

var overheardIDs = []string{"talk-overheard", "talk-overheard-reply"}

// talkHeard is what the listener hears of two others talking nearby, or nothing.
func (b *Town) talkHeard(listener string, e Event) string {
	x := e.Payload.Dialogue
	if e.Kind != "actors_conversed" || e.ActorID == listener || e.Payload.Target == listener || !b.isTownsfolk(e.ActorID) ||
		x.Lost || x.Open || x.Fragment || x.Statement.Intent == "aside" || x.Statement.Intent == "both" || x.Statement.To != "" {
		return ""
	}
	if !b.Entities[listener].aware() || b.Entities[listener].Placement.Cell.FloorID != b.Entities[e.ActorID].Placement.Cell.FloorID ||
		!b.withinEarshot(listener, b.Entities[e.ActorID].Placement.Cell, smallTalkReach) {
		return ""
	}
	words, reply, err := b.exchangeLines(e)
	if err != nil || words == "" {
		return ""
	}
	who, other := capitalized(b.theName(e.ActorID)), b.theName(e.Payload.Target)
	line := b.fillPhrase("talk-overheard", who+" says to "+other+", “"+words+"”", map[string]string{"who": who, "other": other, "words": words})
	if reply != "" {
		line += " " + b.fillPhrase("talk-overheard-reply", capitalized(other)+" answers, “"+reply+"”", map[string]string{"other": capitalized(other), "reply": reply})
	}
	return line
}
