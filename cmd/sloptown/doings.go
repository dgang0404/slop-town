// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// What people are seen doing on a walk or a long wait. In a large town each
// person sitting down, carrying a delivery past or at a hobby had a line of
// their own. Two or more of a kind are told once, together, when it ends
// (owner, 19 December 2026). One alone is told as before.
type doing struct {
	kind string // sitting, carrying or hobby
	who  string
	what string // What they carry, or the hobby.
	line string // The line it would have been.
}

const (
	doingSit   = "sitting"
	doingCarry = "carrying"
	doingHobby = "hobby"
)

// together keeps the first doing of each person in each kind, and only the
// kinds that more than one person was seen at.
func together(all []doing) []doing {
	var once []doing
	count := map[string]int{}
	for _, d := range all {
		if !slices.ContainsFunc(once, func(o doing) bool { return o.kind == d.kind && o.who == d.who && o.what == d.what }) {
			if !slices.ContainsFunc(once, func(o doing) bool { return o.kind == d.kind && o.who == d.who }) {
				count[d.kind]++
			}
			once = append(once, d)
		}
	}
	return slices.DeleteFunc(once, func(d doing) bool { return count[d.kind] < 2 })
}

// tellGames tells the ball games caught: how each ended, and the one still
// going. One only heard is told if none was seen.
func (f *walkNotices) tellGames() {
	games := f.games
	f.games = nil
	seen := slices.ContainsFunc(games, func(w simulation.WatchedGame) bool { return w.Seen })
	var out []string
	for i, w := range games {
		later := slices.ContainsFunc(games[i+1:], func(next simulation.WatchedGame) bool { return next.Game == w.Game && next.Seen == w.Seen })
		if w.Seen == seen && (w.Over || !later) && !slices.Contains(out, w.Brief) {
			out = append(out, w.Brief)
		}
	}
	if len(out) > 0 {
		fmt.Fprintln(f.out, strings.Join(out, " "))
	}
}

// tellDoings tells what people were seen doing, a line for each kind. Names
// left out are in the list that “sights” opens; with no terminal to open it
// in, everyone is named.
func (f *walkNotices) tellDoings() {
	f.tellGames()
	all := f.doings
	f.doings = nil
	if len(all) == 0 {
		return
	}
	folded := together(all)
	few := func(names []string) []string {
		if f.interactive {
			return view.FewNamed(names)
		}
		return names
	}
	var out, details []string
	cut := false
	for _, kind := range []string{doingSit, doingCarry, doingHobby} {
		var whats, who, with []string
		by := map[string][]string{}
		for _, d := range folded {
			if d.kind != kind {
				continue
			}
			details = append(details, d.line)
			if by[d.what] == nil {
				whats = append(whats, d.what)
			}
			by[d.what] = append(by[d.what], d.who)
			if !slices.Contains(who, d.who) {
				who = append(who, d.who)
				with = append(with, d.who+" with "+d.what)
			}
		}
		if len(who) == 0 {
			for _, d := range all {
				if d.kind == kind {
					out = append(out, tidy([]string{d.line}, f.dim))
				}
			}
			continue
		}
		cut = cut || kind != doingHobby && len(few(who)) < len(who) // Hobbies are cut one by one, below.
		switch kind {
		case doingSit:
			out = append(out, capitalizeFirst(walkPhrase("terminal-sit-down", map[string]string{"names": proseList(few(who))})))
		case doingCarry:
			id := "terminal-carry"
			if len(few(with)) < len(with) {
				id = "terminal-carry-others"
			}
			out = append(out, walkPhrase(id, map[string]string{"names": proseList(few(with))}))
		case doingHobby:
			var parts []string
			for _, what := range whats {
				cut = cut || len(few(by[what])) < len(by[what])
				parts = append(parts, walkPhrase("terminal-practising", map[string]string{"names": proseList(few(by[what])), "hobby": what}))
			}
			out = append(out, walkPhrase("terminal-hobbies", map[string]string{"list": strings.Join(parts, "; ")}))
		}
	}
	switch {
	case !f.interactive || len(details) == 0:
	case f.listed > 0: // In the same list as the people noticed.
		f.lists[f.listed-1] = append(f.lists[f.listed-1], details...)
	case cut:
		f.lists = append(f.lists, details)
		out[len(out)-1] += " " + walkPhrase("terminal-open-notices", map[string]string{"number": strconv.Itoa(len(f.lists))})
	}
	for _, line := range out {
		fmt.Fprintln(f.out, line)
	}
}
