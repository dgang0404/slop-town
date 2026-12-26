// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"
)

// Topics (docs/plans/rich-talk.md, part 2, step 1; owner, 22 December 2026).
// What someone can tell is gathered from their own notebook, never the
// world's, one topic for everything they know of a person: “Kai Tanaka” holds
// that they saw Kai out and about, that Kai's lips pressed thin, and what
// Samuel said of Kai. “Tell them about…” lists the topics, freshest first,
// and each topic its notes, with “Whatever seems worth saying” at the top,
// which says the most telling of them (owner's answer: pick, or let it
// choose). A topic with one note is that note, with nothing to open. Only
// news is offered (worth_telling.go), so a face merely seen about the place
// isn't on the list (owner's playtest, 22 December 2026).

// tellTopics are the notes the speaker could tell, each under its topic.
func (b *Town) tellTopics(entries []NotebookEntry, speaker, listener string, seen map[string]bool) []DialogueChoice {
	tell := b.phrase("talk-tell-about", "Tell them about…")
	type note struct {
		choice  DialogueChoice
		telling bool
	}
	var order []string
	notes := map[string][]note{}
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if !b.worthTelling(e) {
			continue // Only news is offered unasked (worth_telling.go).
		}
		if e.Condition != "" && e.Reported == 0 && e.Subject == listener {
			continue // A check-in between the two of them is no news to the other.
		}
		line, words := b.memoryLine(e, speaker, listener)
		if words == "" || seen[words] {
			continue
		}
		seen[words] = true
		topic := b.topicName(b.noteAbout(e), speaker, listener)
		if _, ok := notes[topic]; !ok {
			order = append(order, topic)
		}
		notes[topic] = append(notes[topic], note{DialogueChoice{Line: line, Words: words, About: b.noteAbout(e)}, e.Expression != "" || e.Condition != "" || e.Strength > 0 || e.Reported != 0})
	}
	var out []DialogueChoice
	for _, topic := range order {
		list := notes[topic]
		if len(list) == 1 {
			c := list[0].choice
			c.Group = tell
			out = append(out, c)
			continue
		}
		group := tell + GroupStep + topic
		best := list[0].choice // The freshest, unless one says more.
		for _, n := range list {
			if n.telling {
				best = n.choice
				break
			}
		}
		best.Group, best.Label = group, b.phrase("talk-worth-saying", "Whatever seems worth saying")
		out = append(out, best)
		for _, n := range list {
			c := n.choice
			c.Group = group
			out = append(out, c)
		}
	}
	return out
}

// noteAbout is who a note is about: the one seen, or, in what someone told,
// the one they saw.
func (b *Town) noteAbout(e NotebookEntry) string {
	if e.Reported != 0 {
		if sight, ok := b.reportedObservation(e); ok {
			return sight.Subject
		}
		if fact, ok := b.overheardReport(e); ok {
			return fact.Subject
		}
	}
	return e.Subject
}

// topicName is how a topic reads in the menu.
func (b *Town) topicName(about, speaker, listener string) string {
	switch {
	case about == listener:
		return b.phrase("talk-topic-them", "Them…")
	case about == speaker:
		return b.phrase("talk-topic-me", "Yourself…")
	case b.Entities[about].Kind == Actor && b.Entities[about].Name != "":
		return b.Entities[about].Name + "…"
	}
	return b.phrase("talk-topic-other", "Other things…")
}

// Asking about a topic (owner, 22 December 2026): “What do you know about
// Kai Tanaka?”, for each person in the asker's own notebook, freshest first,
// under Ask. The answer comes from the listener's notebook: the most telling
// thing they have on that person, or that they don't know much. (Step 2 makes
// it a check on what they know and how they feel about the asker.)
// AskAboutIntent, TellAboutIntent and ByName let a typed “ask Ana about Kai”
// or “tell Ana about Kai” name its topic: the line is matched to one on offer
// (byName).
const (
	AskAboutIntent  = "ask_about"
	TellAboutIntent = "tell_about"
	ByName          = "name:"
)

func (b *Town) askAboutLines(entries []NotebookEntry, speaker, listener string) []DialogueChoice {
	group := b.phrase("talk-ask-about-group", "About someone…")
	var out []DialogueChoice
	had := map[string]bool{speaker: true, listener: true}
	for i := len(entries) - 1; i >= 0; i-- {
		about := b.noteAbout(entries[i])
		if had[about] || b.Entities[about].Kind != Actor || b.Entities[about].Name == "" {
			continue
		}
		had[about] = true
		words := strings.ReplaceAll(b.phrase("talk-ask-about", "What do you know about {name}?"), "{name}", b.Entities[about].Name)
		if b.followUp(speaker, listener, about) != nil {
			words = b.askAgainWords(speaker, about) // follow_ups.go
		}
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: about, Intent: AskAboutIntent, Tone: "curious"}, Words: words, Group: group, About: about})
	}
	return out
}

// answerAbout is what the listener says, asked about someone (step 2,
// answers by check; owner's rule, 18 December 2026: a check with modifiers,
// never a coin flip). Knowing nothing, they say so. Knowing something, they
// tell it if the check succeeds: the most telling note they have, else the
// freshest, which goes into the asker's notebook as hearsay from them. The
// check weighs how they feel about the asker (liking, trust), their nature
// (outgoing tells, careful keeps quiet), today's mood, hunger and sleep,
// who else can hear, and whether it's someone they're fond of and the asker
// someone they don't trust. Failing it, they keep it back in their own way:
// refuse, say they couldn't say, ask why, or change the subject.
func (b *Town) answerAbout(listener, asker, about string) (string, uint64) {
	words, source, _ := b.answerAboutOrDeny(listener, asker, about)
	return words, source
}

// answerAboutOrDeny is answerAbout, and whether the answer was a lie: someone
// who knows, keeping it back on a day their denying side shows, says they
// know nothing (step 4; lies_told.go).
func (b *Town) answerAboutOrDeny(listener, asker, about string) (string, uint64, bool) {
	words, source, worth := b.toldOfWorth(listener, asker, about, -1)
	name := b.Entities[about].Name
	if family := b.familyAnswer(listener, about); family != "" && !worth {
		return family, 0, false // Nobody says they hardly know their own brother.
	}
	none := strings.ReplaceAll(b.phrase("reply-ask-about-none", "I don't know much about {name}."), "{name}", name)
	if words == "" {
		return none, 0, false
	}
	if !worth {
		// Only seen about: someone sitting down is nothing to tell of them.
		words, source = b.fillPhrase("reply-ask-about-seen", "Not much. I've seen "+b.pronounObject(about)+" about.", map[string]string{"them": b.pronounObject(about), "key": listener + "/" + about}), 0
	}
	if b.tellsAbout(listener, asker, about) {
		return words, source, false
	}
	if b.ShadowAt(listener, asker)[denial].Shows {
		return none, 0, true
	}
	return b.keepsBack(listener, name), 0, false
}

var askAboutTarget = seededNumber{"tell about", 8, 13} // The number to beat, for each listener, to tell what they know of someone.

// tellsAbout is the check to tell what they know of someone.
func (b *Town) tellsAbout(listener, asker, about string) bool {
	e := b.Entities[listener]
	mods := []int{modifier(e.Affection[asker]), modifier(e.Outgoing), -modifier(e.Careful), b.BodyModifier(listener, b.now)}
	switch t := e.Trust[asker]; {
	case t < 0:
		mods = append(mods, -3) // They don't trust the asker's use of it.
	case t > 0:
		mods = append(mods, modifier(t))
	}
	switch {
	case e.Mood >= 2:
		mods = append(mods, 1)
	case e.Mood <= -2:
		mods = append(mods, -1)
	}
	if e.Affection[about] >= 7 && !b.trusts(listener, asker) {
		mods = append(mods, -2) // Someone they're fond of, to someone they don't trust.
	}
	mods = append(mods, -min(3, b.othersInEarshot(listener, asker))) // People nearby make them careful.
	if b.followUp(asker, listener, about) != nil {
		mods = append(mods, 2) // Asked again on a later day: it matters to them (follow_ups.go).
	}
	return b.check("ask/about/"+listener+"/"+asker+"/"+about, uint64(b.now), b.numberOf(listener, askAboutTarget), mods...)
}

// othersInEarshot is how many people besides these two could hear them.
func (b *Town) othersInEarshot(id, other string) int {
	at, n := b.Entities[id].Placement.Cell, 0
	for ref, e := range b.Entities {
		if ref != id && ref != other && e.Kind == Actor && e.aware() && !e.Dead && e.Placement.Cell.FloorID == at.FloorID && b.withinEarshot(ref, at, smallTalkReach) {
			n++
		}
	}
	return n
}

// keepsBack is how someone keeps back what they know, by their nature: the
// careful refuse, the introverted say they couldn't say, the curious ask
// why, and the rest change the subject.
func (b *Town) keepsBack(listener, name string) string {
	e := b.Entities[listener]
	var ways []string
	if e.Careful >= 6 {
		ways = append(ways, "refuse")
	}
	if e.Outgoing > 0 && e.Outgoing <= introvertedLevel {
		ways = append(ways, "dodge")
	}
	if e.Curious >= 6 {
		ways = append(ways, "ask_back")
	}
	if len(ways) == 0 || e.Outgoing >= outgoingLevel {
		ways = append(ways, "change")
	}
	way := ways[seededSample(b.Seed, "ask/about/way/"+listener, uint64(b.now))%uint64(len(ways))]
	list := "answer_" + way
	said := keepBackPlain[way]
	if b.hasWordList(list) {
		said = b.fillSlots("{~"+list+"}", "ask/about/words/"+listener+"/"+strconv.FormatInt(b.now, 10))
	}
	return strings.ReplaceAll(said, "{name}", name)
}

// keepBackPlain are the plain words, for a town saved before the lists came.
var keepBackPlain = map[string]string{"refuse": "I'd rather not say.", "dodge": "I couldn't really say.", "ask_back": "Why do you want to know?", "change": "Never mind {name}. How are you keeping?"}

var keepBackIDs = []string{"reply-ask-about-seen", "words-answer_seen", "reply-ask-about-kin", "reply-ask-about-home", "words-answer_kin", "words-answer_home", "words-answer_refuse", "words-answer_dodge", "words-answer_ask_back", "words-answer_change"}

// byName matches a line that names its topic, as typed, to one on offer:
// asking about that person, or the first (the most telling) thing to tell of
// them. A full name or a first name does, any case.
func (b *Town) byName(choices []DialogueChoice, line SpeechLine) (SpeechLine, bool) {
	name, ok := strings.CutPrefix(line.Topic, ByName)
	if !ok || (line.Intent != AskAboutIntent && line.Intent != TellAboutIntent) {
		return line, false
	}
	name = strings.ToLower(strings.TrimSpace(name))
	for _, c := range choices {
		full := strings.ToLower(b.Entities[c.About].Name)
		first, _, _ := strings.Cut(full, " ")
		if c.About == "" || (name != full && name != first) || (c.Line.Intent == AskAboutIntent) != (line.Intent == AskAboutIntent) {
			continue
		}
		return c.Line, true
	}
	return line, false
}

// familyAnswer is what someone says of their own family when asked about
// them with nothing to tell: who they are to them. "" for anyone else.
func (b *Town) familyAnswer(listener, about string) string {
	l, a := b.Entities[listener], b.Entities[about]
	if listener == about || a.Kind != Actor {
		return ""
	}
	he := b.pronounSubject(about)
	pick := func(male, female string) string {
		switch he {
		case "he":
			return male
		case "she":
			return female
		}
		return ""
	}
	rel := ""
	switch {
	case l.Partner == about && l.Married:
		rel = pick("husband", "wife")
	case l.Partner == about:
		rel = "partner"
	case slices.Contains(l.Parents, about):
		rel = pick("father", "mother")
	case slices.Contains(a.Parents, listener):
		rel = pick("son", "daughter")
	case len(l.Parents) > 0 && slices.ContainsFunc(l.Parents, func(p string) bool { return slices.Contains(a.Parents, p) }):
		rel = pick("brother", "sister")
	case !b.isFamily(listener, about):
		return ""
	}
	vars := map[string]string{"name": a.Name, "them": b.pronounObject(about), "rel": rel, "key": listener + "/" + about}
	if rel == "" {
		return capitalize(b.fillPhrase("reply-ask-about-home", "{name}? That's family.", vars))
	}
	return capitalize(b.fillPhrase("reply-ask-about-kin", "{name}? That's my {rel}.", vars))
}
