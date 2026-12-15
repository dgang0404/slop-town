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
	if n.opensGroup(2) || !n.opensGroup(3) || n.opensGroup(4) {
		t.Fatal("only the submenu's own number opens it")
	}
	n.opened = group
	out.Reset()
	n.printOptions(&out)
	if got := out.String(); got != group+"\n  3. I saw the porter open the painted door.\n  4. I heard the clerk speak from the other table.\n" {
		t.Fatalf("%q", got)
	}
	if n.opensGroup(3) {
		t.Fatal("an opened submenu's first number picks its line")
	}
	// One memory alone shows as itself.
	one := promptChoice{options: n.options[:3]}
	out.Reset()
	one.printOptions(&out)
	if !strings.Contains(out.String(), "3. I saw the porter") || one.opensGroup(3) {
		t.Fatalf("%q", out.String())
	}
	// The arrow menu folds it into a submenu.
	cmd := townCommand{speech: n}
	cmd.speech.opened = ""
	choices, _, err := townSession{}.menu(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(choices) < 3 || choices[2].label != group || len(choices[2].items) != 2 || choices[2].items[1].value != "4" {
		t.Fatal(choices)
	}
}
