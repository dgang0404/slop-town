// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// Keep only sentences the narrator was already about to print. A numbered
// list stays available while the player scrolls back through this session.
type walkNotices struct {
	interactive bool
	out         io.Writer
	pending     []string
	lists       [][]string
}

func walkingAction(action simulation.ActionKind) bool {
	switch action {
	case simulation.ActionApproach, simulation.ActionGoInto, simulation.ActionEnter, simulation.ActionGoHome, simulation.ActionGoOut, simulation.ActionTravel:
		return true
	}
	return false
}

func (s townSession) flushNotices() {
	if s.narrator != nil && s.narrator.notices != nil {
		s.narrator.notices.flush()
	}
}

// Render ordinary stretches together, so tidy can still group them by place.
// An arrival, expression or other sentence ends the current run immediately.
func (f *walkNotices) write(out io.Writer, lines []string, noticed map[string]bool, dim func(string) string) {
	f.out = out
	start := 0
	for i, line := range lines {
		if !noticed[line] {
			continue
		}
		if i > start {
			f.flush()
			fmt.Fprintln(out, tidy(lines[start:i], dim))
		}
		f.pending = append(f.pending, line)
		start = i + 1
	}
	if start < len(lines) {
		f.flush()
		fmt.Fprintln(out, tidy(lines[start:], dim))
	}
}

func walkPhrase(id string, vars map[string]string) string {
	body, err := lexicon.Pattern(id)
	if err != nil {
		panic(err)
	}
	for key, val := range vars {
		body = strings.ReplaceAll(body, "{"+key+"}", val)
	}
	return body
}

func (f *walkNotices) flush() {
	lines := f.pending
	f.pending = nil
	switch len(lines) {
	case 0:
		return
	case 1:
		fmt.Fprintln(f.out, lines[0])
		return
	}
	heading := walkPhrase("terminal-walk-notices", map[string]string{"count": strconv.Itoa(len(lines))})
	if f.interactive {
		f.lists = append(f.lists, lines)
		hint := walkPhrase("terminal-open-notices", map[string]string{"number": strconv.Itoa(len(f.lists))})
		fmt.Fprintln(f.out, heading, hint)
		return
	}
	fmt.Fprintln(f.out, heading)
	for _, line := range lines {
		fmt.Fprintln(f.out, "  • "+strings.TrimPrefix(line, "You notice "))
	}
}

func (f *walkNotices) open(out io.Writer, line string) bool {
	if f == nil || !f.interactive {
		return false
	}
	value, ok := strings.CutPrefix(line, "sights ")
	if !ok {
		return false
	}
	id, err := strconv.Atoi(value)
	if err != nil || id < 1 || id > len(f.lists) {
		fmt.Fprintln(out, walkPhrase("terminal-no-notices", nil))
		return true
	}
	for _, detail := range f.lists[id-1] {
		fmt.Fprintln(out, detail)
	}
	return true
}
