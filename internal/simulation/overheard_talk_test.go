// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// Two others talking within earshot are heard, words and answer; out of
// earshot, or talking to you yourself, they aren't told this way.
func TestTalkOverheard(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	var others []string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			others = append(others, id)
		}
	}
	if len(others) < 2 {
		t.Skip("too few townsfolk")
	}
	a, z := others[0], others[1]
	here := b.Entities[player].Placement
	putAt(c, a, here, false)
	putAt(c, z, here, false)
	talk := Event{Kind: "actors_conversed", ActorID: a, Scope: c.scope, Tick: 1, Payload: EventPayload{Target: z,
		Dialogue: Exchange{Statement: SpeechLine{Intent: "personal", Topic: "review"}, Words: "Lovely day for it.", Reply: "Isn't it just."}}}
	line := b.talkHeard(player, talk)
	if !strings.Contains(line, b.Entities[a].Name) || !strings.Contains(line, "Lovely day for it.") || !strings.Contains(line, "Isn't it just.") {
		t.Fatal(line)
	}
	toMe := talk
	toMe.Payload.Target = player
	if line := b.talkHeard(player, toMe); line != "" {
		t.Fatal("talk to you told as overheard:", line)
	}
	far := here
	far.Cell.X += 20
	far.Cell.Y += 20
	putAt(c, a, far, false)
	if line := b.talkHeard(player, talk); line != "" {
		t.Fatal("heard from out of earshot:", line)
	}
}
