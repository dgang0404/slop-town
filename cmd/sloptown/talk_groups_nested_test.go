package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A submenu inside a submenu (rich talk part 2): every line and submenu has a
// number of its own, a one-level menu numbers as it always did, and opening
// goes a level at a time.
func TestNestedTalkGroups(t *testing.T) {
	tell, kai := "Tell them about…", "Tell them about…"+simulation.GroupStep+"Kai…"
	n := promptChoice{options: []promptOption{
		{label: "Hello."},
		{label: "Saw Ana.", group: tell},
		{label: "Whatever seems worth saying", group: kai},
		{label: "Kai winked.", group: kai},
		{label: "Saw Kai.", group: kai},
		{label: "Bye."},
	}}
	lines, groups := n.numbers()
	all := append(slices.Clone(lines), groups[tell], groups[kai])
	slices.Sort(all)
	if !slices.Equal(all, []int{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatal(lines, groups)
	}
	if lines[0] != 1 || groups[tell] != 2 || lines[5] != 3 || lines[1] != 4 || groups[kai] != 5 || lines[2] != 6 {
		t.Fatal(lines, groups)
	}
	if _, g, ok := n.pick(5); !ok || g != kai {
		t.Fatal(g, ok)
	}
	var out strings.Builder
	n.opened = tell
	n.printOptions(&out)
	if !strings.Contains(out.String(), "4. Saw Ana.") || !strings.Contains(out.String(), "5. Kai…") || strings.Contains(out.String(), "Kai winked") {
		t.Fatal(out.String())
	}
}
