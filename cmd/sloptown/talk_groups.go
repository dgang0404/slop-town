package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// A talk line can sit in a submenu, such as “Tell them about…” for the
// memories the menu has no room for (dialogue.go). The numbers count what is
// listed first: the lines outside submenus and the submenus themselves run
// 1, 2, 3 with no gaps. The lines inside submenus take the numbers after those,
// so each line has one number of its own. It picks that line whether or not its
// submenu is open, and replays and the arrow menu need no extra step.

// A group can be a path, its parts joined by simulation.GroupStep: “Tell them
// about… › Kai Tanaka…” opens inside “Tell them about…” (talk_topics.go, rich
// talk part 2). Numbers go level by level: the list, then each submenu's own
// submenus and lines in the order they come, then theirs.

// topGroup is the first part of a group's path.
func topGroup(group string) string {
	top, _, _ := strings.Cut(group, simulation.GroupStep)
	return top
}

// within reports whether group is path or lies inside it.
func within(group, path string) bool {
	return group == path || strings.HasPrefix(group, path+simulation.GroupStep)
}

// groupSize is how many lines sit in the group, or inside it.
func (n *promptChoice) groupSize(group string) int {
	count := 0
	for _, o := range n.options {
		if o.group != "" && within(o.group, group) {
			count++
		}
	}
	return count
}

// folds reports whether option i belongs inside a submenu. Every submenu
// folds, even with one line, so the acts are always where they were
// (opening_menu.go).
func (n *promptChoice) folds(i int) bool {
	return n.options[i].group != ""
}

// children are what sits directly in a submenu, in order: each a line (its
// index) or a submenu (its path).
func (n *promptChoice) children(path string) (lines []int, subs []string, order []string) {
	seen := map[string]bool{}
	for i, o := range n.options {
		switch {
		case o.group == path:
			lines = append(lines, i)
			order = append(order, "")
		case strings.HasPrefix(o.group, path+simulation.GroupStep):
			rest := strings.TrimPrefix(o.group, path+simulation.GroupStep)
			next, _, _ := strings.Cut(rest, simulation.GroupStep)
			sub := path + simulation.GroupStep + next
			if !seen[sub] {
				seen[sub] = true
				subs = append(subs, sub)
				order = append(order, sub)
			}
		}
	}
	return lines, subs, order
}

// numbers gives each option its number, and each submenu its own.
func (n *promptChoice) numbers() (lines []int, groups map[string]int) {
	lines, groups = make([]int, len(n.options)), map[string]int{}
	next := 1
	var queue []string
	for i, o := range n.options {
		if !n.folds(i) {
			lines[i] = next
			next++
		} else if top := topGroup(o.group); groups[top] == 0 {
			groups[top] = next
			next++
			queue = append(queue, top)
		}
	}
	for len(queue) > 0 { // Each submenu's own submenus and lines, level by level.
		path := queue[0]
		queue = queue[1:]
		inside, _, order := n.children(path)
		l := 0
		for _, sub := range order {
			if sub == "" {
				lines[inside[l]] = next
				l++
			} else {
				groups[sub] = next
				queue = append(queue, sub)
			}
			next++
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
// opened, only what's in it is listed, under its name.
func (n *promptChoice) printOptions(out io.Writer) {
	lines, groups := n.numbers()
	if n.opened != "" {
		fmt.Fprintf(out, "%s\n", strings.ReplaceAll(n.opened, simulation.GroupStep, " "))
		inside, _, order := n.children(n.opened)
		l := 0
		for _, sub := range order {
			if sub == "" {
				i := inside[l]
				l++
				fmt.Fprintf(out, "  %d. %s\n", lines[i], n.options[i].label)
				continue
			}
			fmt.Fprintf(out, "  %d. %s\n", groups[sub], sub[strings.LastIndex(sub, simulation.GroupStep)+len(simulation.GroupStep):])
		}
		return
	}
	shown := map[string]bool{}
	for i, o := range n.options {
		switch {
		case !n.folds(i):
			fmt.Fprintf(out, "  %d. %s\n", lines[i], o.label)
		case !shown[topGroup(o.group)]:
			top := topGroup(o.group)
			fmt.Fprintf(out, "  %d. %s\n", groups[top], top)
			shown[top] = true
		}
	}
}
