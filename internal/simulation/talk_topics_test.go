// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// What someone can tell sits under topics from their own notebook: faces seen
// about share one, a person with several notes has their own with "Whatever
// seems worth saying" first, and nothing is lost (rich talk part 2, step 1).
func TestTellTopics(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player {
			others = append(others, id)
		}
	}
	if len(others) < 4 {
		t.Skip("too few people")
	}
	listener, kai := others[0], others[1]
	entries := []NotebookEntry{
		{Tick: 1, SourceSequence: 1, Subject: others[2], Action: SightFace},
		{Tick: 2, SourceSequence: 2, Subject: others[3], Action: SightFace},
		{Tick: 3, SourceSequence: 3, Subject: kai, Action: SightFace},
		{Tick: 4, SourceSequence: 4, Subject: kai, Action: SightExpression, Expression: "winking"},
	}
	got := b.tellTopics(entries, player, listener, map[string]bool{})
	tell := b.phrase("talk-tell-about", "Tell them about…")
	seen, kaiTopic := tell+GroupStep+b.phrase("talk-topic-seen", "Who you've seen about…"), tell+GroupStep+b.Entities[kai].Name+"…"
	count := map[string]int{}
	var worth []DialogueChoice
	for _, c := range got {
		count[c.Group]++
		if c.Label != "" {
			worth = append(worth, c)
		}
		if strings.Contains(c.Words, "{") || c.Words == "" {
			t.Fatal("bad words:", c)
		}
	}
	// Three faces seen share a topic, with "whatever seems worth saying" first;
	// Kai's face changing is Kai's one other note, so it stands alone.
	if count[seen] != 4 || count[kaiTopic] != 0 || count[tell] != 1 || len(worth) != 1 || worth[0].Group != seen {
		t.Fatalf("%v %+v", count, got)
	}
	if !strings.Contains(worth[0].Label, "worth") {
		t.Fatal(worth[0].Label)
	}
}

// Asking about someone (rich talk part 2, step 1): one line for each person
// in the asker's notebook, answered from the listener's own notes, or that
// they don't know much; and a line typed by name matches the one on offer,
// the most telling thing to tell before a face merely seen.
func TestAskAndTellAbout(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player {
			others = append(others, id)
		}
	}
	if len(others) < 3 {
		t.Skip("too few people")
	}
	listener, kai, ana := others[0], others[1], others[2]
	mine := []NotebookEntry{
		{Tick: 1, SourceSequence: 1, Subject: kai, Action: SightFace},
		{Tick: 2, SourceSequence: 2, Subject: ana, Action: SightFace},
		{Tick: 3, SourceSequence: 3, Subject: kai, Action: SightExpression, Expression: "winking"},
		{Tick: 4, SourceSequence: 4, Subject: listener, Action: SightFace},
	}
	asks := b.askAboutLines(mine, player, listener)
	if len(asks) != 2 || asks[0].About != kai || asks[1].About != ana || !strings.Contains(asks[0].Words, b.Entities[kai].Name) {
		t.Fatalf("%+v", asks)
	}
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[listener] = []NotebookEntry{{Tick: 5, SourceSequence: 5, Subject: kai, Action: SightExpression, Expression: "winking"}}
	if words, _ := b.answerAbout(listener, player, kai); !strings.Contains(words, b.Entities[kai].Name) || strings.Contains(words, "don't know") {
		t.Fatal(words)
	}
	if words, _ := b.answerAbout(listener, player, ana); !strings.Contains(words, "don't know much") {
		t.Fatal(words)
	}
	choices := append(b.tellTopics(mine, player, listener, map[string]bool{}), asks...)
	first := strings.ToLower(strings.Fields(b.Entities[kai].Name)[0])
	if line, ok := b.byName(choices, SpeechLine{Intent: TellAboutIntent, Topic: ByName + first}); !ok {
		t.Fatal("telling by first name", line, ok)
	} else if told := choices[slicesIndex(choices, line)]; told.Group == b.phrase("talk-tell-about", "Tell them about…")+GroupStep+b.phrase("talk-topic-seen", "Who you've seen about…") {
		t.Fatal("a face seen came before more to tell", told)
	}
	if line, ok := b.byName(choices, SpeechLine{Intent: AskAboutIntent, Topic: ByName + strings.ToUpper(b.Entities[ana].Name)}); !ok || line != asks[1].Line {
		t.Fatal("asking by full name", line, ok)
	}
	if _, ok := b.byName(choices, SpeechLine{Intent: AskAboutIntent, Topic: ByName + "nobody here"}); ok {
		t.Fatal("an unknown name matched")
	}
}

func slicesIndex(choices []DialogueChoice, line SpeechLine) int {
	for i, c := range choices {
		if c.Line == line {
			return i
		}
	}
	return 0
}
