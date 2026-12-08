// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// After something is said, the short menu offers the few lines that fit best.
func TestShortMenuAfterSmallTalk(t *testing.T) {
	b := villageAt(t, Easy, 42).town
	porter := "town/porter"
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
	b.ContentVersion = quietTalkVersion
	if got := b.ShortChoices(player, porter, choices, []SpeechLine{NewsLine}); len(got) != len(choices) {
		t.Fatal("older town shortened the menu")
	}
}
