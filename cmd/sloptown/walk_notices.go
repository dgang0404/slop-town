// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"slices"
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
	names       []string // Who each pending notice is about.
	troubled    []string // Faces seen on a walk with something wrong in them, a few at most.
	waiting     bool     // The pending notices came on a long wait, not a walk.
	dim         func(string) string
	// A long wait's turns, held back until it ends: if only a few people
	// passed, each turn is printed as it would have been; if more, they're
	// gathered like a walk's.
	held         [][]string
	heldNoticed  map[string]bool
	heldAttached map[string]bool
	heldPassers  map[string]string
	heldNames    map[string]string
	heldFaces    map[string]bool // Faces seen, and whether they're calm.
	heldDoings   map[string]doing
	doings       []doing // What people were seen doing (doings.go).
	lists        [][]string
	listed       int // The list this walk or wait made, counted from 1, or 0.
}

// waitNoticesPlain is how many passers-by a long wait still tells one by
// one, as before; more are gathered under one line, as on a walk.
const waitNoticesPlain = 8

// A walk's summary names the first few people noticed, and tells a few of the
// troubled faces. The rest are in the list (owner, 19 December 2026).
const noticesNamed, facesOnWalk = 3, 2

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

// walk tells one step of a walk. Everyone noticed on the way is kept for one
// summary when the walk ends, each with their face if it showed; faces says
// which lines are faces, and whether they're calm. Anything else is told as it
// happens. On the last step the summary comes before the arrival.
func (f *walkNotices) walk(out io.Writer, lines []string, noticed map[string]bool, names map[string]string, faces map[string]bool, doings map[string]doing, first, last bool, dim func(string) string) {
	if first {
		f.flush()
		f.listed = 0
	}
	f.out, f.dim, f.waiting = out, dim, false
	var rest []string
	for i, line := range lines {
		switch {
		case noticed[line]:
			f.pending, f.names = append(f.pending, line), append(f.names, names[line])
		case isFace(line, faces):
			if i > 0 && noticed[lines[i-1]] {
				f.pending[len(f.pending)-1] += " " + line
			}
			f.trouble(line, faces)
		case doings[line].kind != "":
			f.doings = append(f.doings, doings[line])
		default:
			rest = append(rest, line)
		}
	}
	if last && !first {
		f.flush()
	}
	if len(rest) > 0 {
		fmt.Fprintln(out, tidy(rest, dim))
	}
	if last {
		f.flush()
	}
}

// write tells any other turn. A long wait's are held until it ends, and a
// passer-by's expression then (attached) stays with them in the list.
func (f *walkNotices) write(out io.Writer, lines []string, noticed, attached map[string]bool, passers, names map[string]string, faces map[string]bool, doings map[string]doing, waiting bool, dim func(string) string) {
	if waiting {
		if len(f.pending)+len(f.troubled)+len(f.doings) > 0 {
			f.flush()
		}
		f.out, f.dim = out, dim
		f.held = append(f.held, lines)
		for _, line := range lines {
			if d, ok := doings[line]; ok {
				if f.heldDoings == nil {
					f.heldDoings = map[string]doing{}
				}
				f.heldDoings[line] = d
			}
			if noticed[line] {
				if f.heldNoticed == nil {
					f.heldNoticed, f.heldAttached = map[string]bool{}, map[string]bool{}
				}
				f.heldNoticed[line] = true
				if f.heldPassers == nil {
					f.heldPassers, f.heldNames = map[string]string{}, map[string]string{}
				}
				f.heldPassers[line], f.heldNames[line] = passers[line], names[line]
			}
			if attached[line] && f.heldAttached != nil {
				f.heldAttached[line] = true
			}
			if calm, face := faces[line]; face {
				if f.heldFaces == nil {
					f.heldFaces = map[string]bool{}
				}
				f.heldFaces[line] = calm
			}
		}
		return
	}
	f.flush()
	f.out, f.dim = out, dim
	if len(lines) > 0 {
		fmt.Fprintln(out, tidy(lines, dim))
	}
}

// flushHeld prints a long wait's held turns.
func (f *walkNotices) flushHeld() {
	held, noticed, attached, passers, names, faces := f.held, f.heldNoticed, f.heldAttached, f.heldPassers, f.heldNames, f.heldFaces
	f.held, f.heldNoticed, f.heldAttached, f.heldPassers, f.heldNames, f.heldFaces = nil, nil, nil, nil, nil, nil
	held = f.takeDoings(held)
	f.listed = 0
	passed := map[string]bool{}
	for _, lines := range held {
		for _, line := range lines {
			if noticed[line] {
				passed[passers[line]] = true
			}
		}
	}
	if len(passed) <= waitNoticesPlain {
		for i, lines := range held {
			if i == len(held)-1 {
				f.tellDoings() // Before how the wait ended.
			}
			if len(lines) > 0 {
				fmt.Fprintln(f.out, tidy(lines, f.dim))
			}
		}
		return
	}
	// Everyone who passed goes in one list, told where the first of them
	// was noticed; the rest of each minute is told as it would have been.
	// Each person is listed once, as first noticed. In such a crowd nobody's
	// going by is told, and only a few troubled faces are.
	var list, who []string
	listed := map[string]bool{}
	first := -1
	rests := make([][]string, len(held))
	for i, lines := range held {
		for j, line := range lines {
			switch {
			case noticed[line] && listed[passers[line]]:
			case noticed[line]:
				list, who = append(list, line), append(who, names[line])
				listed[passers[line]] = true
				if first < 0 {
					first = i
				}
			case attached[line] && j > 0 && noticed[lines[j-1]]:
				if list[len(list)-1] == lines[j-1] || strings.HasPrefix(list[len(list)-1], lines[j-1]+" ") {
					list[len(list)-1] += " " + line
				}
				f.trouble(line, faces)
			case goesBy(line):
			case isFace(line, faces):
				f.trouble(line, faces)
			default:
				rests[i] = append(rests[i], line)
			}
		}
	}
	waited := f.doings
	f.doings = nil
	for i, rest := range rests {
		if i == len(rests)-1 {
			f.doings = waited
			f.tellDoings()
		}
		if len(rest) > 0 {
			fmt.Fprintln(f.out, tidy(rest, f.dim))
		}
		if i == first {
			f.pending, f.names, f.waiting = list, who, true
			f.flush()
		}
	}
}

// takeDoings takes out of a wait's turns what more than one person was seen
// doing, to tell together.
func (f *walkNotices) takeDoings(held [][]string) [][]string {
	doings := f.heldDoings
	f.heldDoings = nil
	var all []doing
	for _, lines := range held {
		for _, line := range lines {
			if d, ok := doings[line]; ok {
				all = append(all, d)
			}
		}
	}
	f.doings = together(all)
	folds := map[string]bool{}
	for _, d := range f.doings {
		folds[d.kind] = true
	}
	left := make([][]string, len(held))
	for i, lines := range held {
		for _, line := range lines {
			if !folds[doings[line].kind] {
				left[i] = append(left[i], line)
			}
		}
	}
	return left
}

// trouble keeps a face with something wrong in it to tell after the summary,
// a few at most.
func (f *walkNotices) trouble(line string, faces map[string]bool) {
	if calm, face := faces[line]; face && !calm && len(f.troubled) < facesOnWalk && !slices.Contains(f.troubled, line) {
		f.troubled = append(f.troubled, line)
	}
}

func isFace(line string, faces map[string]bool) bool {
	_, face := faces[line]
	return face
}

// goesBy reports a line that only says someone passed close (social-passing).
func goesBy(line string) bool {
	line = ansi.ReplaceAllString(line, "")
	return strings.HasSuffix(line, " passes close by.") || strings.HasSuffix(line, " goes by within arm’s reach.")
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
	lines, names, troubled := f.pending, f.names, f.troubled
	f.pending, f.names, f.troubled = nil, nil, nil
	if len(lines) < 2 || !f.interactive {
		// Told in full here, with their faces: only the others' are left.
		troubled = slices.DeleteFunc(troubled, func(face string) bool {
			return slices.ContainsFunc(lines, func(line string) bool { return strings.HasSuffix(line, " "+face) })
		})
	}
	defer func() {
		if len(troubled) > 0 {
			fmt.Fprintln(f.out, strings.Join(troubled, " "))
		}
		f.tellDoings()
	}()
	switch {
	case len(lines) == 0:
		return
	case len(lines) == 1:
		fmt.Fprintln(f.out, lines[0])
		return
	}
	id := "terminal-walk-notices"
	if len(lines) <= noticesNamed {
		id = "terminal-walk-few"
	}
	if f.waiting {
		id = "terminal-wait-notices"
	}
	heading := walkPhrase(id, map[string]string{"count": strconv.Itoa(len(lines)), "names": proseList(names[:min(len(names), noticesNamed)])})
	if f.interactive {
		f.lists = append(f.lists, lines)
		f.listed = len(f.lists)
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
