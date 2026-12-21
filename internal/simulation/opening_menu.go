// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Opening a talk offered eighteen to twenty-two lines to everyone in a large
// town (owner, 19 December 2026). What most talks open with, and anything
// particular to this person (a loss, an account to check, an answer owed),
// stays on the list. The rest sits under what it's for. Nothing is taken
// away, and a list this short is left as it is.
const openingMenuSize = 8

// OpeningChoices puts the lines of a long opening list into submenus.
func (b *Town) OpeningChoices(choices []DialogueChoice) []DialogueChoice {
	shown, groups := 0, map[string]bool{}
	for _, c := range choices {
		if c.Group == "" || !groups[c.Group] {
			shown++
		}
		groups[c.Group] = true
	}
	if b == nil || shown <= openingMenuSize {
		return choices
	}
	folded := make([]DialogueChoice, len(choices))
	for i, c := range choices {
		if c.Group == "" {
			c.Group = b.openingGroup(c.Line)
		}
		folded[i] = c
	}
	return folded
}

// openingGroup is the submenu an opening line belongs in, or "" for the list.
func (b *Town) openingGroup(line SpeechLine) string {
	ask := func() string { return b.phrase("talk-ask-about", "Ask them about…") }
	switch line.Intent {
	case "ask":
		if line == checkInQuestion || line == NewsLine || line.Topic == lastNightTopic {
			return ""
		}
		return ask()
	case "notice", oldDaysIntent, eggIntent, goodsIntent, mindIntent, "ask_address", "ask_number":
		return ask()
	case "share", "relay", "confirm", "offer_address", "offer_number":
		return b.phrase("talk-tell-about", "Tell them about…")
	case "joke", "remark", roughTalkIntent:
		return b.phrase("talk-small", "Small talk…")
	case "bond", walkOutIntent, closeIntent, openIntent:
		return b.phrase("talk-between", "Between the two of you…")
	case "personal":
		switch {
		case line.Topic == "shake" || line.Topic == "salute" || threadTalkLine(line) || line.Topic == "feel-back" || feelAnswerLine(line) || loopLine(line) || lookLine(line) || dishLine(line) || line.Topic == worryTopic:
			return b.phrase("talk-small", "Small talk…")
		case line.Topic == tellSelf:
			return b.phrase("talk-between", "Between the two of you…") // telling.go
		case asksToWalk(line.Topic):
			return b.phrase("talk-between", "Between the two of you…") // walk_together.go
		case lessonTopic(line.Topic):
			return ask()
		}
	}
	return ""
}
