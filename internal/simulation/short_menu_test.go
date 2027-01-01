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

func TestConversationChoices(t *testing.T) {
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	gentle, blunt := NewsLine, NewsLine
	gentle.Tone, gentle.Words = "gently", "A choice of words"
	blunt.Tone = "bluntly"
	otherSource := NewsLine
	otherSource.Source = 55
	options := []DialogueChoice{
		{Line: NewsLine}, {Line: blunt, Group: "Ask bluntly…"},
		{Line: otherSource}, {Line: WalkYesLine}, {Line: WalkNoLine},
		{Line: ThreadOnLine}, {Line: checkInQuestion},
	}
	before := slices.Clone(options)
	direct, rest, asked := b.ConversationChoices(player, "", options, []SpeechLine{gentle})
	if len(asked) != 2 || asked[0].Line != NewsLine || asked[1].Line != blunt || len(direct) != 3 || direct[0].Line != WalkYesLine || direct[1].Line != WalkNoLine || direct[2].Line != ThreadOnLine || len(rest) != 2 || rest[0].Line != otherSource {
		t.Fatal(direct, rest, asked)
	}
	if !slices.Equal(options, before) {
		t.Fatal("changed the available lines")
	}
	if _, _, asked = b.ConversationChoices(player, "", options, nil); len(asked) != 0 {
		t.Fatal("another conversation inherited questions")
	}
}

func TestConversationTopics(t *testing.T) {
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	review := SpeechLine{Intent: "personal", Topic: "review", Tone: "plain"}
	options := []DialogueChoice{
		{Line: greetingLine}, {Line: review}, {Line: WalkNoLine},
		{Line: SpeechLine{Topic: bornAskTopic + "age"}},
		{Line: SpeechLine{Topic: opinionAskTopic + "town"}},
		{Line: SpeechLine{Topic: endTalkTopic}},
	}
	direct, rest, asked := b.ConversationChoices(player, "", options, []SpeechLine{review})
	if len(asked) != 1 || asked[0].Line != review || len(direct) != 1 || direct[0].Line != WalkNoLine {
		t.Fatal(direct, asked)
	}
	var groups []string
	for _, c := range rest {
		groups = append(groups, c.Group)
	}
	if !slices.Equal(groups, []string{
		"More topics…" + GroupStep + "Greet…",
		"Ask…" + GroupStep + "Age and birthday…",
		"Ask…" + GroupStep + "Life in town…",
		"End the talk…",
	}) {
		t.Fatal(groups)
	}
}

func TestTellExpressions(t *testing.T) {
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	person := b.TownsfolkID(1)
	e := NotebookEntry{SourceSequence: 1, Subject: person, Action: SightExpression, Expression: "winking"}
	if b.Notebooks == nil {
		b.Notebooks = map[string][]NotebookEntry{}
	}
	b.Notebooks[player] = []NotebookEntry{e}
	original := DialogueChoice{Line: e.speechLine("share", "plain"), Words: plainPrefix + "I saw a wink."}
	_, other, _ := b.ConversationChoices(player, b.TownsfolkID(2), []DialogueChoice{original}, nil)
	if len(other) != 1 || other[0].Group != "Tell…"+GroupStep+"Expressions I noticed…" || other[0].Label != "I saw a wink." || other[0].Words != original.Words {
		t.Fatal(other)
	}
}
