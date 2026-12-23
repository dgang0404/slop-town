package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTellThemAboutFoldsAndOpens(t *testing.T) {
	const group = "Tell them about…"
	n := promptChoice{phrase: "what to say", options: []promptOption{
		{label: "Hello."}, {label: "How are you holding up?"},
		{label: "I saw the porter open the painted door.", group: group},
		{label: "I heard the clerk speak from the other table.", group: group},
	}}
	var out bytes.Buffer
	n.printOptions(&out)
	if got := out.String(); got != "  1. Hello.\n  2. How are you holding up?\n  3. Tell them about…\n" {
		t.Fatalf("%q", got)
	}
	if _, g, ok := n.pick(3); !ok || g != group {
		t.Fatal("the submenu's number doesn't open it")
	}
	n.opened = group
	out.Reset()
	n.printOptions(&out)
	if got := out.String(); got != group+"\n  4. I saw the porter open the painted door.\n  5. I heard the clerk speak from the other table.\n" {
		t.Fatalf("%q", got)
	}
	// One memory alone still folds, so a submenu is always where it was (the act menu, opening_menu.go).
	one := promptChoice{options: n.options[:3]}
	out.Reset()
	one.printOptions(&out)
	if !strings.Contains(out.String(), "3. Tell them about…") || one.last() != 4 {
		t.Fatalf("%q", out.String())
	}
	// The arrow menu folds it into a submenu.
	cmd := townCommand{speech: n}
	cmd.speech.opened = ""
	choices, _, err := townSession{}.menu(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) < 3 || choices[2].label != group || len(choices[2].items) != 2 || choices[2].items[1].value != "5" {
		t.Fatal(choices)
	}
}

// What's listed runs 1, 2, 3 whatever is folded away between the lines, and
// every number picks one thing (owner's playtest, 19 December 2026: the list
// went from 14 to 43).
func TestTalkNumbersHaveNoGaps(t *testing.T) {
	n := promptChoice{phrase: "what to say", options: []promptOption{
		{label: "Hello."},
		{label: "a", group: "Tell them about…"}, {label: "b", group: "Tell them about…"}, {label: "c", group: "Tell them about…"},
		{label: "d", group: "Ask gently…"}, {label: "e", group: "Ask bluntly…"}, {label: "f", group: "Ask gently…"}, {label: "g", group: "Ask bluntly…"},
		{label: "Shall we shake hands?"},
	}}
	var out bytes.Buffer
	n.printOptions(&out)
	if got := out.String(); got != "  1. Hello.\n  2. Tell them about…\n  3. Ask gently…\n  4. Ask bluntly…\n  5. Shall we shake hands?\n" {
		t.Fatalf("%q", got)
	}
	picked := map[string]bool{}
	for i := 1; i <= n.last(); i++ {
		option, group, ok := n.pick(i)
		what := group
		if group == "" {
			what = n.options[option].label
		}
		if !ok || picked[what] {
			t.Fatal(i, what, ok)
		}
		picked[what] = true
	}
	if len(picked) != len(n.options)+3 {
		t.Fatal(picked)
	}
	for _, i := range []int{-1, 0, n.last() + 1} {
		if _, _, ok := n.pick(i); ok {
			t.Fatal(i, "picks something")
		}
	}
	n.opened = "Ask gently…"
	out.Reset()
	n.printOptions(&out)
	if got := out.String(); got != "Ask gently…\n  9. d\n  10. f\n" {
		t.Fatalf("%q", got)
	}
}
