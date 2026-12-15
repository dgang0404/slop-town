package main

import (
	"fmt"
	"io"
)

// A talk line can sit in a submenu, such as “Tell them about…” for the
// memories the menu has no room for (dialogue.go). Its lines keep their
// numbers: the submenu shows as one numbered line, the number of its first
// line, and entering that number opens it. Any of its numbers still picks
// that line directly, so replays and the arrow menu need no extra step.

// groupSize is how many lines sit in the group.
func (n *promptChoice) groupSize(group string) int {
	count := 0
	for _, o := range n.options {
		if o.group == group {
			count++
		}
	}
	return count
}

// folded reports whether option i shows only as its submenu's line.
func (n *promptChoice) folded(i int) bool {
	g := n.options[i].group
	return g != "" && g != n.opened && n.groupSize(g) > 1
}

// opensGroup reports whether entering number i opens a submenu rather than
// picking a line: i is the first line of a folded submenu.
func (n *promptChoice) opensGroup(i int) bool {
	if i < 1 || i > len(n.options) || !n.folded(i-1) {
		return false
	}
	for j := 0; j < i-1; j++ {
		if n.options[j].group == n.options[i-1].group {
			return false
		}
	}
	return true
}

// printOptions lists the choices, a folded submenu as one line. Once a
// submenu is opened, only its lines are listed, under its name.
func (n *promptChoice) printOptions(out io.Writer) {
	if n.opened != "" {
		fmt.Fprintf(out, "%s\n", n.opened)
		for i, o := range n.options {
			if o.group == n.opened {
				fmt.Fprintf(out, "  %d. %s\n", i+1, o.label)
			}
		}
		return
	}
	shown := map[string]bool{}
	for i, o := range n.options {
		switch {
		case !n.folded(i):
			fmt.Fprintf(out, "  %d. %s\n", i+1, o.label)
		case !shown[o.group]:
			fmt.Fprintf(out, "  %d. %s\n", i+1, o.group)
			shown[o.group] = true
		}
	}
}
