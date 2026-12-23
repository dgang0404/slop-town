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
