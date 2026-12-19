package main

import (
	"fmt"
	"io"
	"slices"
)

// A talk line can sit in a submenu, such as “Tell them about…” for the
// memories the menu has no room for (dialogue.go). The numbers count what is
// listed first: the lines outside submenus and the submenus themselves run
// 1, 2, 3 with no gaps. The lines inside submenus take the numbers after those,
// so each line has one number of its own. It picks that line whether or not its
// submenu is open, and replays and the arrow menu need no extra step.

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

// folds reports whether option i belongs inside a submenu. One line alone stays
// in the list.
func (n *promptChoice) folds(i int) bool {
	g := n.options[i].group
	return g != "" && n.groupSize(g) > 1
}

// numbers gives each option its number, and each submenu its own.
func (n *promptChoice) numbers() (lines []int, groups map[string]int) {
	lines, groups = make([]int, len(n.options)), map[string]int{}
	next := 1
	for i, o := range n.options {
		if !n.folds(i) {
			lines[i] = next
			next++
		} else if groups[o.group] == 0 {
			groups[o.group] = next
			next++
		}
	}
	for _, o := range n.options { // Each submenu's lines together, in the submenus' order.
		if o.group == "" || groups[o.group] == 0 {
			continue
		}
		for i, inside := range n.options {
			if inside.group == o.group && lines[i] == 0 {
				lines[i] = next
				next++
			}
		}
	}
	return lines, groups
}

// pick is what a number chooses: an option, or a submenu to open.
func (n *promptChoice) pick(number int) (option int, group string, ok bool) {
	lines, groups := n.numbers()
	for g, at := range groups {
		if at == number {
			return 0, g, true
		}
	}
	option = slices.Index(lines, number)
	return option, "", number > 0 && option >= 0
}

// last is the highest number there is to enter.
func (n *promptChoice) last() int {
	_, groups := n.numbers()
	return len(n.options) + len(groups)
}

// printOptions lists the choices, a submenu as one line. Once a submenu is
// opened, only its lines are listed, under its name.
func (n *promptChoice) printOptions(out io.Writer) {
	lines, groups := n.numbers()
	if n.opened != "" {
		fmt.Fprintf(out, "%s\n", n.opened)
		for i, o := range n.options {
			if o.group == n.opened {
				fmt.Fprintf(out, "  %d. %s\n", lines[i], o.label)
			}
		}
		return
	}
	shown := map[string]bool{}
	for i, o := range n.options {
		switch {
		case !n.folds(i):
			fmt.Fprintf(out, "  %d. %s\n", lines[i], o.label)
		case !shown[o.group]:
			fmt.Fprintf(out, "  %d. %s\n", groups[o.group], o.group)
			shown[o.group] = true
		}
	}
}
