// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// The act menu (docs/plans/rich-talk.md, part 2; owner, 22 December 2026).
// Opening a talk lists what you can do, every built act, always in one fixed
// order so each is always in the same place: Greet, Ask, Tell, Answer,
// Offer, Promise, Refuse, Apologise, Thank, Joke or tease, Confide, Lie, Warn,
// Invite, Agree, Disagree, Change the subject, End the talk; then chat. Each line goes
// under its act; a submenu it already had (a topic, a tone) opens inside its
// act. An act joins the list once it's built. An act with nothing to do just
// now isn't shown at all (owner, 24 December 2026: "the menu is for doing
// things", not for trying something and being told no); the acts that are
// shown keep their order.

// Chat is talk itself (owner, 26 December 2026): its lines stand in the
// talk menu as they are, after the acts so the acts keep their places,
// with no Chat… to open first. Joking and teasing are one act, Joke or
// tease….

// talkAct is an act in the menu: its key and the phrase for its name.
type talkAct struct{ key, label string }

var talkActs = []talkAct{
	{"greet", "Greet…"},
	{"ask", "Ask…"},
	{"tell", "Tell…"},
	{"answer", "Answer…"},
	{"chat", "Chat…"},
	{"offer", "Offer…"},
	{"promise", "Promise…"},
	{"refuse", "Refuse…"},
	{"apologise", "Apologise…"},
	{"thank", "Thank…"},
	{"joke", "Joke or tease…"},
	{"confide", "Confide…"},
	{"lie", "Lie…"},
	{"warn", "Warn…"},
	{"invite", "Invite…"},
	{"agree", "Agree…"},
	{"disagree", "Disagree…"},
	{"change", "Change the subject…"},
	{"end", "End the talk…"},
}

// OpeningChoices puts an opening's lines under their acts, in the acts' order.
func (b *Town) OpeningChoices(choices []DialogueChoice) []DialogueChoice {
	if b == nil || len(choices) == 0 {
		return choices
	}
	under := map[string][]DialogueChoice{}
	for _, c := range choices {
		act := b.actOf(c.Line)
		label := b.actLabel(act)
		switch {
		case act.key == "chat" && c.Group == "":
			// Said as it is, in the talk menu itself.
		case act.key == "chat":
			if rest, ok := strings.CutPrefix(c.Group, "Ask "); ok && rest != "" {
				c.Group = strings.ToUpper(rest[:1]) + rest[1:] // A tone of its own, “Gently…”.
			}
		case c.Group == "":
			c.Group = label
		case strings.HasPrefix(c.Group, b.phrase("talk-tell-about", "Tell them about…")):
			c.Group = label + strings.TrimPrefix(c.Group, b.phrase("talk-tell-about", "Tell them about…")) // A topic opens inside Tell (talk_topics.go).
		default:
			inner := c.Group // A tone, or careful words, inside its act: “Ask gently…” reads “Gently…” there.
			if rest, ok := strings.CutPrefix(inner, "Ask "); ok && rest != "" {
				inner = strings.ToUpper(rest[:1]) + rest[1:]
			}
			c.Group = label + GroupStep + inner
		}
		under[act.key] = append(under[act.key], c)
	}
	var out []DialogueChoice
	for _, act := range talkActs {
		if act.key != "chat" {
			out = append(out, under[act.key]...)
		}
	}
	return append(out, under["chat"]...) // After the acts, which keep their places.
}

func (b *Town) actLabel(act talkAct) string { return b.phrase("talk-act-"+act.key, act.label) }

// actOf is the act a line is.
func (b *Town) actOf(line SpeechLine) talkAct {
	find := func(key string) talkAct {
		for _, a := range talkActs {
			if a.key == key {
				return a
			}
		}
		return talkActs[4] // Chat, said as it is.
	}
	switch { // Refuse, Change the subject and End the talk (talk_acts.go).
	case refuses(line):
		return find("refuse")
	case changesSubject(line):
		return find("change")
	case endsTalk(line):
		return find("end")
	case line.Topic == danceTopic:
		return find("invite") // night_talk.go
	case strings.HasPrefix(line.Topic, doorTopic):
		return find("ask")
	case gangAskLine(line):
		return find("ask") // Whose corner it is (gang_talk.go).
	case bornAskLine(line):
		return find("ask") // Their age or birthday (born_talk.go).
	case strings.HasPrefix(line.Topic, seenTopic):
		return find("tell") // Whom they saw where (seen_where.go).
	case strings.HasPrefix(line.Topic, falseTopic):
		return find("lie")
	case opinionAskLine(line):
		return find("ask") // What they make of a matter (opinions.go).
	case feelTellLine(line):
		return find("tell") // How they feel (feelings_told.go).
	case thankKindLine(line):
		return find("thank") // For a kindness (kindness.go).
	}
	if line.Intent == closeIntent {
		switch line.Topic {
		case "check", closeLikeAsk:
			return find("ask") // In a private evening (close_talk.go).
		case closeLikeTell, closePraise:
			return find("tell")
		case closeLaugh:
			return find("joke")
		case "stop":
			return find("refuse")
		}
	}
	switch line.Intent {
	case "greet", condoleIntent, gravesideIntent:
		return find("greet")
	case "ask", AskAboutIntent, missedIntent, askWrongIntent, "notice", "ask_witness", "ask_address", "ask_number", oldDaysIntent, eggIntent, goodsIntent, mindIntent, thingIntent, hobbyAskIntent, askQuietlyIntent, askFoodIntent, showAskIntent:
		return find("ask")
	case "share", "relay", "confirm", "confirm_source", "offer_address", "offer_number", "wild_news", tellPartIntent, passRumorIntent, correctIntent, TellSecretIntent, passLieIntent:
		return find("tell")
	case "respond", "answer_first", "pick_up", "answer_bond", hobbyYesIntent, hobbyNoIntent, showYesIntent, showNoIntent:
		return find("answer")
	case helpIntent, workIntent, consoleIntent:
		return find("offer")
	case PromiseIntent:
		return find("promise")
	case WarnIntent:
		return find("warn")
	case LieIntent, rumorIntent:
		return find("lie")
	case apologyIntent, brokeSorryIntent, brokePayIntent:
		return find("apologise")
	case thankIntent:
		return find("thank")
	case "joke":
		return find("joke") // A teasing sense of humour's own line too.
	case teaseIntent:
		return find("joke") // Joke or tease….
	case confideIntent, SecretIntent:
		return find("confide")
	case walkOutIntent, closeIntent, openIntent, hobbyInviteIntent:
		return find("invite")
	case confrontIntent, disagreeViewIntent:
		return find("disagree")
	case agreeViewIntent:
		return find("agree")
	}
	switch {
	case owedLine(line):
		return find(owedAct(line)) // A follow-up (owed.go).
	case line.Topic == loopTopic+"sorry":
		return find("apologise") // Saying sorry for a row (loops.go).
	case line.Topic == loopTopic+"sorry-yes" || line.Topic == loopTopic+"sorry-no":
		return find("answer") // Taking a sorry, or not.
	case line.Topic == "shake" || line.Topic == "salute":
		return find("greet")
	case line.Topic == "serve":
		return find("offer")
	case line == WalkYesLine || line == WalkNoLine || feelAnswerLine(line):
		return find("answer")
	case asksToWalk(line.Topic):
		return find("invite")
	case lessonTopic(line.Topic):
		return find("ask")
	case line.Topic == tellSelf:
		return find("tell")
	}
	return find("chat")
}
