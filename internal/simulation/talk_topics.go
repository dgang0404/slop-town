// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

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
		out = append(out, DialogueChoice{Line: SpeechLine{Topic: about, Intent: AskAboutIntent, Tone: "curious"}, Words: words, Group: group, About: about})
	}
	return out
}

// answerAbout is what the listener says, asked about someone: the most
// telling note they have on them, else the freshest, else that they don't
// know much.
func (b *Town) answerAbout(listener, asker, about string) (string, uint64) {
	entries := b.Notebooks[listener]
	words, source := "", uint64(0)
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		if b.noteAbout(e) != about {
			continue
		}
		line, said := b.memoryLine(e, listener, asker)
		if said == "" {
			continue
		}
		telling := e.Expression != "" || e.Condition != "" || e.Strength > 0 || e.Reported != 0
		if words == "" || telling {
			words, source = said, line.Source
		}
		if telling {
			break
		}
	}
	if words == "" {
		return strings.ReplaceAll(b.phrase("reply-ask-about-none", "I don't know much about {name}."), "{name}", b.Entities[about].Name), 0
	}
	return words, source
}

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
