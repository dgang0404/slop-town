// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

// The act menu (docs/plans/rich-talk.md, part 2; owner, 22 December 2026).
// Opening a talk lists what you can do, every built act, always in one fixed
// order so each is always in the same place: Greet, Ask, Tell, Answer, Chat,
// Offer, Promise, Refuse, Apologise, Thank, Joke, Tease, Confide, Lie, Warn,
// Invite, Agree, Disagree, Change the subject, End the talk. Each line goes
// under its act; a submenu it already had (a topic, a tone) opens inside its
// act. An act joins the list once it's built; a built act with nothing to say
// just now still shows, with a line that says why (WhyIntent), which the
// terminal shows without saying anything. Nothing is taken away.

// WhyIntent marks a line that only says why an act has nothing just now.
const WhyIntent = "why"

// talkAct is an act in the menu: its key, and the phrases for its name and
// for why it has nothing just now. built: whether the game has it yet.
type talkAct struct {
	key, label, why string
	built           bool
}

var talkActs = []talkAct{
	{"greet", "Greet…", "You've said hello already.", true},
	{"ask", "Ask…", "There's nothing you can think to ask just now.", true},
	{"tell", "Tell…", "You've nothing to tell them just now.", true},
	{"answer", "Answer…", "There's nothing to answer: they haven't asked you anything.", true},
	{"chat", "Chat…", "Nothing comes to mind to chat about.", true},
	{"offer", "Offer…", "There's nothing you could offer them just now.", true},
	{"promise", "Promise…", "There's nothing you could promise them just now.", true},
	{"refuse", "Refuse…", "", false},
	{"apologise", "Apologise…", "There's nothing you owe them an apology for.", true},
	{"thank", "Thank…", "", false},
	{"joke", "Joke…", "No joke comes to mind.", true},
	{"tease", "Tease…", "Nothing to tease them about just now.", true},
	{"confide", "Confide…", "There's nothing you'd confide in them just now.", true},
	{"lie", "Lie…", "There's nobody you could make something up about just now.", true},
	{"warn", "Warn…", "There's nobody you'd warn them about just now.", true},
	{"invite", "Invite…", "There's nothing to ask them along to just now.", true},
	{"agree", "Agree…", "", false},
	{"disagree", "Disagree…", "They haven't said anything you'd dispute.", true},
	{"change", "Change the subject…", "", false},
	{"end", "End the talk…", "", false},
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
		if !act.built && len(under[act.key]) == 0 {
			continue
		}
		lines := under[act.key]
		if len(lines) == 0 {
			lines = []DialogueChoice{{Line: SpeechLine{Topic: act.key, Intent: WhyIntent}, Words: b.phrase("talk-why-"+act.key, act.why), Group: b.actLabel(act)}}
		}
		out = append(out, lines...)
	}
	return out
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
		return talkActs[4] // Chat.
	}
	switch line.Intent {
	case WhyIntent:
		return find(line.Topic) // Why an act has nothing just now, given by the line itself.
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
	case apologyIntent:
		return find("apologise")
	case "joke":
		if line.Topic == "tease" {
			return find("tease") // A teasing sense of humour's own line.
		}
		return find("joke")
	case teaseIntent:
		return find("tease")
	case confideIntent, SecretIntent:
		return find("confide")
	case walkOutIntent, closeIntent, openIntent, hobbyInviteIntent:
		return find("invite")
	case confrontIntent:
		return find("disagree")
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
