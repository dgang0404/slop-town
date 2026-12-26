// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// What someone can tell sits under topics from their own notebook: only news
// (worth_telling.go), so faces merely seen and doors opened aren't there; a
// person with several notes has their own topic with "Whatever seems worth
// saying" first, and one note alone stands by itself (rich talk part 2).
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
	listener, kai, ana := others[0], others[1], others[2]
	entries := []NotebookEntry{
		{Tick: 1, SourceSequence: 1, Subject: others[3], Action: SightFace},
		{Tick: 2, SourceSequence: 2, Subject: ana, Action: ActionRest},
		{Tick: 3, SourceSequence: 3, Subject: ana, Action: hobbyAction("painting")},
		{Tick: 4, SourceSequence: 4, Subject: kai, Action: SightFace},
		{Tick: 5, SourceSequence: 5, Subject: kai, Action: SightExpression, Expression: "winking"},
		{Tick: 6, SourceSequence: 6, Subject: kai, Action: SightFall},
	}
	got := b.tellTopics(entries, player, listener, map[string]bool{})
	tell := b.phrase("talk-tell-about", "Tell them about…")
	kaiTopic := tell + GroupStep + b.Entities[kai].Name + "…"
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
	// Kai: a fall and a wink, with "whatever seems worth saying" first; Ana's
	// painting alone; no faces, no sitting down.
	if count[kaiTopic] != 3 || count[tell] != 1 || len(got) != 4 || len(worth) != 1 || worth[0].Group != kaiTopic {
		t.Fatalf("%v %+v", count, got)
	}
	if !strings.Contains(worth[0].Label, "worth") {
		t.Fatal(worth[0].Label)
	}
	// A check-in between the player and the listener isn't news to tell
	// them; the same check-in is news to someone else.
	checked := []NotebookEntry{{Tick: 7, SourceSequence: 7, Subject: listener, Condition: needsSeat}, {Tick: 8, SourceSequence: 8, Subject: listener, Condition: shaken, Asked: true}}
	if got := b.tellTopics(checked, player, listener, map[string]bool{}); len(got) != 0 {
		t.Fatal("told them of their own check-in:", got)
	}
	if got := b.tellTopics(checked, player, kai, map[string]bool{}); len(got) != 3 { // Two, and "whatever seems worth saying" first.
		t.Fatal("a check-in on the player isn't news to anyone else:", got)
	}
}

// Asking about someone (rich talk part 2, step 1): one line for each person
// in the asker's notebook, answered from the listener's own notes, or that
// they don't know much; and a line typed by name matches the one on offer,
// the most telling thing to tell.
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
	// Asked, a check (step 2): warm and trusting, they mostly tell, and it
	// passes on as hearsay; distrustful, they mostly keep it back, in words
	// of their own, and nothing passes on.
	feel := func(liking, trust int) (told, kept int) {
		e := b.Entities[listener]
		e.Affection, e.Trust = map[string]int{player: liking}, map[string]int{player: trust}
		e.Outgoing, e.Careful, e.Mood = 5, 5, 0 // An ordinary nature, so it's the feeling that counts.
		b.Entities[listener] = e
		for tick := int64(1); tick <= 40; tick++ {
			b.now = tick
			words, source := b.answerAbout(listener, player, kai)
			if strings.Contains(words, "{") || words == "" {
				t.Fatal("bad words:", words)
			}
			if source != 0 {
				told++
			} else {
				kept++
			}
		}
		return
	}
	if told, kept := feel(10, 10); told <= kept {
		t.Fatal("warm and trusting, they kept it back more often than not", told, kept)
	}
	if told, kept := feel(1, -5); kept <= told {
		t.Fatal("distrustful, they told more often than not", told, kept)
	}
	if words, _ := b.answerAbout(listener, player, ana); !strings.Contains(words, "don't know much") {
		t.Fatal(words)
	}
	choices := append(b.tellTopics(mine, player, listener, map[string]bool{}), asks...)
	first := strings.ToLower(strings.Fields(b.Entities[kai].Name)[0])
	if line, ok := b.byName(choices, SpeechLine{Intent: TellAboutIntent, Topic: ByName + first}); !ok {
		t.Fatal("telling by first name", line, ok)
	} else if line.Source != 3 {
		t.Fatal("not the face Kai pulled", line)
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
