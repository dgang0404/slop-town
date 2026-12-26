// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Opening a talk lists the acts, always in one fixed order (rich talk part 2;
// owner, 22 December 2026): every line under its act, nothing lost, an act
// with nothing to do left out (owner, 24 December 2026: "the menu is for
// doing things"), and a submenu a line had opening inside its act.
func TestTheActMenu(t *testing.T) {
	t.Parallel()
	b := townOf(t, 42, TownVillage, 0, nil).town
	line := func(intent, topic string) DialogueChoice {
		return DialogueChoice{Line: SpeechLine{Topic: topic, Intent: intent}, Words: intent + " " + topic}
	}
	want := map[string][]DialogueChoice{
		"Greet…":         {line(condoleIntent, "loss"), line("greet", "greeting"), line("personal", "shake")},
		"Ask…":           {{Line: checkInQuestion, Words: "How are you?"}, {Line: NewsLine, Words: "What's new?"}, line("ask_witness", "town/guest"), line(eggIntent, "eggs")},
		"Tell…":          {line("share", "town/guest"), line("offer_number", "phone")},
		"Answer…":        {line("answer_bond", "date")},
		"":               {line("personal", "review"), line("bond", "flirt"), line("remark", "mess")}, // Chat, said as it is.
		"Offer…":         {line(helpIntent, "help")},
		"Joke or tease…": {line("joke", "pun"), line("joke", "tease"), line(teaseIntent, "tease-work")},
		"Invite…":        {line(closeIntent, "ask")},
		"Disagree…":      {line(confrontIntent, "lie")},
	}
	var all []DialogueChoice
	for _, lines := range want {
		all = append(all, lines...)
	}
	blunt := DialogueChoice{Line: line("ask", "news").Line, Words: "News. Go.", Group: "Ask bluntly…"}
	all = append(all, blunt)
	got := b.OpeningChoices(all)
	var order []string
	for _, c := range got {
		top, _, _ := strings.Cut(c.Group, GroupStep)
		if len(order) == 0 || order[len(order)-1] != top {
			order = append(order, top)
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
	if len(got) != len(all) {
		t.Fatal("lines were lost or added", len(got), len(all))
	}
	fixed := []string{"Greet…", "Ask…", "Tell…", "Answer…", "Offer…", "Joke or tease…", "Invite…", "Disagree…", ""} // Promise, Apologise, Confide, Lie and Warn have nothing here.
	for i := range fixed {
		fixed[i] = b.spelled(fixed[i], b.region()) // A Midwest town's spelling (region.go).
	}
	if !slices.Equal(order, fixed) {
		t.Fatal("the acts aren't in their order:", order)
	}

}
