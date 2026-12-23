// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Topics (docs/plans/rich-talk.md, part 2, step 1; owner, 22 December 2026).
// What someone can tell is gathered from their own notebook, never the
// world's, one topic for everything they know of a person: “Kai Tanaka” holds
// that they saw Kai out and about, that Kai's lips pressed thin, and what
// Samuel said of Kai. “Tell them about…” lists the topics, freshest first,
// and each topic its notes, with “Whatever seems worth saying” at the top,
// which says the most telling of them (owner's answer: pick, or let it
// choose). A topic with one note is that note, with nothing to open. Faces
// merely seen about the place, the most of what anyone knows, share one
// topic, so the list isn't a wall of them (owner's playtest, 22 December
// 2026: 28 and more on the first morning).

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
		line, words := b.memoryLine(e, speaker, listener)
		if words == "" || seen[words] {
			continue
		}
		seen[words] = true
		topic := b.topicName(b.noteAbout(e), speaker, listener)
		if e.Reported == 0 && e.Action == SightFace {
			topic = b.phrase("talk-topic-seen", "Who you've seen about…") // A face seen is little news on its own: one topic for them all.
		}
		if _, ok := notes[topic]; !ok {
			order = append(order, topic)
		}
		notes[topic] = append(notes[topic], note{DialogueChoice{Line: line, Words: words}, e.Expression != "" || e.Condition != "" || e.Strength > 0 || e.Reported != 0})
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
