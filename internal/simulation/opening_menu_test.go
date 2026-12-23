// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Opening a talk lists the acts, always in one fixed order (rich talk part 2;
// owner, 22 December 2026): every line under its act, nothing lost, a built
// act with nothing in it saying why, an act not built yet left out, and a
// submenu a line had opening inside its act.
func TestTheActMenu(t *testing.T) {
	t.Parallel()
	b := townOf(t, 42, TownVillage, 0, nil).town
	line := func(intent, topic string) DialogueChoice {
		return DialogueChoice{Line: SpeechLine{Topic: topic, Intent: intent}, Words: intent + " " + topic}
	}
	want := map[string][]DialogueChoice{
		"Greet…":    {line(condoleIntent, "loss"), line("greet", "greeting"), line("personal", "shake")},
		"Ask…":      {{Line: checkInQuestion, Words: "How are you?"}, {Line: NewsLine, Words: "What's new?"}, line("ask_witness", "town/guest"), line(eggIntent, "eggs")},
		"Tell…":     {line("share", "town/guest"), line("offer_number", "phone")},
		"Answer…":   {line("answer_bond", "date")},
		"Chat…":     {line("personal", "review"), line("bond", "flirt"), line("remark", "mess")},
		"Offer…":    {line(helpIntent, "help")},
		"Joke…":     {line("joke", "pun")},
		"Tease…":    {line("joke", "tease"), line(teaseIntent, "tease-work")},
		"Invite…":   {line(closeIntent, "ask")},
		"Disagree…": {line(confrontIntent, "lie")},
	}
	var all []DialogueChoice
	for _, lines := range want {
		all = append(all, lines...)
	}
	blunt := DialogueChoice{Line: line("ask", "news").Line, Words: "News. Go.", Group: "Ask bluntly…"}
	all = append(all, blunt)
	got := b.OpeningChoices(all)
	var order []string
	why := map[string]bool{}
	for _, c := range got {
		top, _, _ := strings.Cut(c.Group, GroupStep)
		if len(order) == 0 || order[len(order)-1] != top {
			order = append(order, top)
		}
		if c.Line.Intent == WhyIntent {
			why[top] = true
			continue
		}
		if c.Line == blunt.Line && c.Words == blunt.Words {
			if c.Group != "Ask…"+GroupStep+"Bluntly…" {
				t.Fatal("a tone submenu isn't inside its act:", c.Group)
			}
			continue
		}
		if !slices.ContainsFunc(want[c.Group], func(w DialogueChoice) bool { return w.Line == c.Line && w.Words == c.Words }) {
			t.Fatalf("%q is under %q", c.Words, c.Group)
		}
	}
	if len(got) != len(all)+len(why) {
		t.Fatal("lines were lost or added", len(got), len(all), why)
	}
	fixed := []string{"Greet…", "Ask…", "Tell…", "Answer…", "Chat…", "Offer…", "Promise…", "Apologise…", "Joke…", "Tease…", "Confide…", "Lie…", "Warn…", "Invite…", "Disagree…"}
	for i := range fixed {
		fixed[i] = b.spelled(fixed[i], b.region()) // A Midwest town's spelling (region.go).
	}
	if !slices.Equal(order, fixed) {
		t.Fatal("the acts aren't in their order:", order)
	}
	if !why[b.spelled("Apologise…", b.region())] || !why["Confide…"] || !why["Promise…"] || !why["Lie…"] || !why["Warn…"] || len(why) != 5 {
		t.Fatal("an empty act doesn't say why:", why)
	}
}
