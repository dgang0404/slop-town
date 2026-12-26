// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// After something is said, the short menu offers the few lines that fit best.
func TestShortMenuAfterSmallTalk(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	porter := workerID(t, b, 1)
	choices := []DialogueChoice{
		{Line: greetingLine, Words: "Hello."},
		{Line: checkInQuestion, Words: "How are you holding up?"},
		{Line: NewsLine, Words: "What have you seen around here?"},
		{Line: HelpLine, Words: "Is there anything I can help you with?"},
		{Line: SpeechLine{Topic: "number", Intent: "ask_number"}, Words: "What number can I reach you on?"},
		{Line: WorkLine, Words: "Could I lend a hand with the work?"},
		{Line: SpeechLine{Topic: "lina", Intent: likeIntent}, Words: "What's Lina like?"},
	}
	words := func(cs []DialogueChoice) []string {
		var w []string
		for _, c := range cs {
			w = append(w, c.Words)
		}
		return w
	}
	if got := b.ShortChoices(player, porter, choices, nil); len(got) != len(choices) {
		t.Fatal("shortened before anything was said", words(got))
	}
	got := words(b.ShortChoices(player, porter, choices, []SpeechLine{NewsLine}))
	if want := []string{"Is there anything I can help you with?", "Could I lend a hand with the work?", "What's Lina like?"}; !slices.Equal(got, want) {
		t.Fatal(got)
	}
	got = words(b.ShortChoices(player, porter, choices, []SpeechLine{NewsLine, HelpLine, WorkLine}))
	if want := []string{"How are you holding up?", "What's Lina like?"}; !slices.Equal(got, want) {
		t.Fatal("said lines came back, or the greeting or number was offered", got)
	}
	// After a line of chat, a joke or a tease, the rest of that act's lines,
	// whatever their number: you stay chatting until you choose otherwise.
	tale := SpeechLine{Topic: loopTopic + "tale/goon", Intent: "personal", Tone: "plain"}
	chat := append(slices.Clone(choices),
		DialogueChoice{Line: tale, Words: "And then?"},
		DialogueChoice{Line: SpeechLine{Topic: loopTopic + "tale/twist", Intent: "personal", Tone: "plain"}, Words: "But then..."},
		DialogueChoice{Line: SpeechLine{Topic: loopTopic + "tale/end", Intent: "personal", Tone: "plain"}, Words: "The end."},
		DialogueChoice{Line: SpeechLine{Topic: loopTopic + "flirt/open", Intent: "personal", Tone: "plain"}, Words: "Hello, you."})
	got = words(b.ShortChoices(player, porter, chat, []SpeechLine{NewsLine, tale}))
	if want := []string{"What's Lina like?", "But then...", "The end.", "Hello, you."}; !slices.Equal(got, want) {
		t.Fatal("after chat, not the rest of chat:", got)
	}

}
