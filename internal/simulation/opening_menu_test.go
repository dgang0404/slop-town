// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// A long opening list folds under what each line is for, with nothing lost.
// What's particular to this person stays on the list, and a short list is
// left alone.
func TestALongOpeningListFolds(t *testing.T) {
	t.Parallel()
	b := townOf(t, 42, TownVillage, 0, nil).town
	line := func(intent, topic string) DialogueChoice {
		return DialogueChoice{Line: SpeechLine{Topic: topic, Intent: intent}, Words: intent + " " + topic}
	}
	open := []DialogueChoice{line(condoleIntent, "loss"), line("greet", "greeting"), {Line: checkInQuestion, Words: "How are you?"},
		{Line: NewsLine, Words: "What's new?"}, line(helpIntent, "help"), line("ask_witness", "town/guest"), line("answer_bond", "date"), line("personal", "review")}
	folded := map[string][]DialogueChoice{
		"Ask them about…":         {line("ask", "sounds"), line("ask", "hearsay"), line(eggIntent, "eggs"), line("personal", "ask/bridge")},
		"Tell them about…":        {line("share", "town/guest"), line("offer_number", "phone")},
		"Small talk…":             {line("joke", "tease"), line("personal", "shake"), line("remark", "mess")},
		"Between the two of you…": {line("bond", "flirt"), line(closeIntent, "ask")},
	}
	if got := b.OpeningChoices(open); !slices.Equal(got, open) {
		t.Fatal("a short list folded", got)
	}
	all := slices.Clone(open)
	for _, lines := range folded {
		all = append(all, lines...)
	}
	all = append(all, DialogueChoice{Line: line("ask", "news").Line, Words: "News. Go.", Group: "Ask bluntly…"})
	got := b.OpeningChoices(all)
	if len(got) != len(all) {
		t.Fatal("lines were lost", len(got), len(all))
	}
	for i, c := range got {
		if c.Line != all[i].Line || c.Words != all[i].Words {
			t.Fatal("a line changed", c)
		}
		want := all[i].Group
		for group, lines := range folded {
			if slices.Contains(lines, all[i]) {
				want = group
			}
		}
		if c.Group != want {
			t.Fatalf("%q is under %q, not %q", c.Words, c.Group, want)
		}
	}
}
