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
	group := talk
	for intent, want := range map[string]string{askTableIntent: "asks the group", drawInIntent: "into the group conversation", cutInIntent: "cuts in to ask the group"} {
		group.Payload.Dialogue.Statement = SpeechLine{Topic: tableTopic, Intent: intent}
		if line := b.talkHeard(player, group); !strings.Contains(line, want) || !strings.Contains(line, talk.Payload.Dialogue.Reply) {
			t.Fatal(intent, line)
		}
	}
	group.Payload.Dialogue.Statement.Intent = askQuietlyIntent
	if line := b.talkHeard(player, group); line != "" {
		t.Fatal("private words heard by a bystander", line)
	}
	row := talk // A row talked through is heard through; a heart-to-heart only as quiet talk.
	row.Payload.Dialogue = Exchange{Statement: SpeechLine{Intent: "personal", Topic: loopTopic + "row/open"}, Words: "We need to talk.", Reply: "Go on, then."}
	row.Payload.Dialogue.Loop[0], row.Payload.Dialogue.Loop[1] = "You never listen.", "That's not fair."
	if line := b.talkHeard(player, row); !strings.Contains(line, "You never listen.") || !strings.Contains(line, "That's not fair.") {
		t.Fatal("a row heard only to its first line:", line)
	}
	heart := row
	heart.Payload.Dialogue.Statement.Topic = loopTopic + "heart/open"
	if line := b.talkHeard(player, heart); strings.Contains(line, "You never listen.") || !strings.Contains(line, "talk quietly") {
		t.Fatal("a heart-to-heart told for the room:", line)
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
