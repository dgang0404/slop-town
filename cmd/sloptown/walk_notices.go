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
	waiting     bool // The pending notices came on a long wait, not a walk.
	dim         func(string) string
	// A long wait's turns, held back until it ends: if only a few people
	// passed, each turn is printed as it would have been; if more, they're
	// gathered like a walk's.
	held         [][]string
	heldNoticed  map[string]bool
	heldAttached map[string]bool
	heldPassers  map[string]string
	lists        [][]string
}

// waitNoticesPlain is how many passers-by a long wait still tells one by
// one, as before; more are gathered under one line, as on a walk.
const waitNoticesPlain = 8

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
// An arrival, expression or other sentence ends the current run immediately,
// except a passer-by's expression on a long wait (attached), which stays with
// them in the list.
func (f *walkNotices) write(out io.Writer, lines []string, noticed, attached map[string]bool, passers map[string]string, waiting bool, dim func(string) string) {
	f.out, f.dim = out, dim
	if waiting {
		if len(f.pending) > 0 {
			f.flush()
		}
		f.held = append(f.held, lines)
		for _, line := range lines {
			if noticed[line] {
				if f.heldNoticed == nil {
					f.heldNoticed, f.heldAttached = map[string]bool{}, map[string]bool{}
				}
				f.heldNoticed[line] = true
				if f.heldPassers == nil {
					f.heldPassers = map[string]string{}
				}
				f.heldPassers[line] = passers[line]
			}
			if attached[line] {
				f.heldAttached[line] = true
			}
		}
		return
	}
	f.flushHeld()
	f.split(lines, noticed)
}

// flushHeld prints a long wait's held turns.
func (f *walkNotices) flushHeld() {
	held, noticed, attached, passers := f.held, f.heldNoticed, f.heldAttached, f.heldPassers
	f.held, f.heldNoticed, f.heldAttached, f.heldPassers = nil, nil, nil, nil
	passed := map[string]bool{}
	for _, lines := range held {
		for _, line := range lines {
			if noticed[line] {
				passed[passers[line]] = true
			}
		}
	}
	if len(passed) <= waitNoticesPlain {
		for _, lines := range held {
			fmt.Fprintln(f.out, tidy(lines, f.dim))
		}
		return
	}
	// Everyone who passed goes in one list, told where the first of them
	// was noticed; the rest of each minute is told as it would have been.
	// Each person is listed once, as first noticed.
	var list []string
	listed := map[string]bool{}
	first := -1
	rests := make([][]string, len(held))
	for i, lines := range held {
		for j, line := range lines {
			switch {
			case noticed[line] && listed[passers[line]]:
			case noticed[line]:
				list = append(list, line)
				listed[passers[line]] = true
				if first < 0 {
					first = i
				}
			case attached[line] && j > 0 && noticed[lines[j-1]]:
				if list[len(list)-1] == lines[j-1] || strings.HasPrefix(list[len(list)-1], lines[j-1]+" ") {
					list[len(list)-1] += " " + line
				} else {
					rests[i] = append(rests[i], line) // Theirs, but they were listed earlier.
				}
			default:
				rests[i] = append(rests[i], line)
			}
		}
	}
	for i, rest := range rests {
		if len(rest) > 0 {
			fmt.Fprintln(f.out, tidy(rest, f.dim))
		}
		if i == first {
			f.pending, f.waiting = list, true
			f.flush()
		}
	}
}

func (f *walkNotices) split(lines []string, noticed map[string]bool) {
	out, dim := f.out, f.dim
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
		f.waiting = false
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
	if len(f.held) > 0 {
		f.flushHeld()
	}
	lines := f.pending
	f.pending = nil
	switch {
	case len(lines) == 0:
		return
	case len(lines) == 1:
		fmt.Fprintln(f.out, lines[0])
		return
	}
	id := "terminal-walk-notices"
	if f.waiting {
		id = "terminal-wait-notices"
	}
	heading := walkPhrase(id, map[string]string{"count": strconv.Itoa(len(lines))})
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
