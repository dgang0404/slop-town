// SPDX-License-Identifier: GPL-3.0-or-later
package view

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// What a look tells, kept short, the same for the page and the terminal
// (owner, 19 December 2026). On a busy street it ran to eight lines of eggs
// and three for each person. Nothing is lost: examining someone says who they
// are and how they look, and examining the coop counts its eggs.
const (
	crowdFrom   = 3  // From this many people, they're told together.
	peopleMax   = 5  // More people in one place than a handful are counted.
	peopleNamed = 3  // The people named when they are.
	eggKindsMax = 5  // More kinds of egg than a handful are told together.
	eggsNamed   = 3  // The kinds named when they are.
	fullOfEggs  = 24 // From this many eggs, a place is full of them.
)

// ShortText is a scene's text with a crowd, and a coop of many kinds of egg,
// told briefly. Who each person is and a contented face are left to a closer
// look; trouble in a face, someone asleep and the dead keep their own lines.
// With grouped, people in the same place share a sentence. The tidy terminal
// groups everything by place itself.
func ShortText(scene simulation.Scene, grouped bool) string {
	lines := FoldEggs(strings.Split(scene.Text, "\n"))
	var people []simulation.ObservedTarget
	for _, t := range scene.Targets {
		if d := scene.Details[t.Ref]; slices.Contains(lines, d.Line) && slices.Contains([]string{"standing", "sitting", "sitting at the table", "crouching"}, d.State) {
			people = append(people, t)
		}
	}
	// Both crowd summaries and the tidy terminal move people away
	// from their details. Restore names before reordering those lines.
	if scene.NamedText != "" && (!grouped || len(people) >= crowdFrom) {
		lines = FoldEggs(strings.Split(scene.NamedText, "\n"))
	}
	if len(people) < crowdFrom {
		return strings.Join(lines, "\n")
	}
	drop := map[string]bool{} // Each person's sentences name them, so no other's match.
	var places []string
	byPlace := map[string][]string{}
	for _, t := range people {
		d := scene.Details[t.Ref]
		drop[d.Recognition] = true
		if d.Calm {
			drop[d.Expression], drop[d.MoodLook] = true, true
		}
		state, named := strings.CutPrefix(d.Label, t.Name)
		if !grouped || !named {
			continue
		}
		drop[d.Line] = true
		where := strings.TrimSpace(state) + " " + d.Location
		if byPlace[where] == nil {
			places = append(places, where)
		}
		byPlace[where] = append(byPlace[where], personSeen(t.Name, d.First))
	}
	delete(drop, "")
	told := false
	var out []string
	for _, line := range lines {
		if !drop[line] {
			out = append(out, line)
			continue
		}
		if told {
			continue
		}
		told = true
		for _, where := range places {
			names := byPlace[where]
			is := " is "
			if len(names) > 1 {
				is = " are "
			}
			out = append(out, capital(list(FewNamed(names)))+is+strings.TrimSpace(where)+".")
		}
	}
	return strings.Join(out, "\n")
}

var (
	eggLine = regexp.MustCompile(`^You see (?:the|an?) ([^.]+?) egg in ((?:the|your) [^.]+)\.$`)
	colours = regexp.MustCompile("\x1b\\[[0-9;]*m") // A turn's news is in bold.
)

// FoldEggs tells the eggs in one place in one sentence, when they're of more
// kinds than a handful.
func FoldEggs(lines []string) []string {
	kinds, count := map[string][]string{}, map[string]int{}
	holder := make([]string, len(lines))
	for i, line := range lines {
		m := eggLine.FindStringSubmatch(colours.ReplaceAllString(line, ""))
		if m == nil {
			continue
		}
		holder[i] = m[2]
		count[m[2]]++
		if !slices.Contains(kinds[m[2]], m[1]) {
			kinds[m[2]] = append(kinds[m[2]], m[1])
		}
	}
	told := map[string]bool{}
	var out []string
	for i, line := range lines {
		in := holder[i]
		if len(kinds[in]) <= eggKindsMax {
			out = append(out, line)
			continue
		}
		if told[in] {
			continue
		}
		told[in] = true
		holds := " holds eggs: "
		if count[in] >= fullOfEggs {
			holds = " is full of eggs: "
		}
		out = append(out, capital(in)+holds+strings.Join(kinds[in][:eggsNamed], ", ")+" and "+
			simulation.CountWord(len(kinds[in])-eggsNamed)+" other kinds.")
	}
	return out
}

// FewNamed is the people in one place: a handful by name, and of more than
// that the first few and how many others.
func FewNamed(names []string) []string {
	if len(names) <= peopleMax {
		return names
	}
	return append(slices.Clone(names[:peopleNamed]), simulation.CountWord(len(names)-peopleNamed)+" others")
}

// personSeen is someone in the middle of a sentence: a name as it is, anyone
// else by what they are, “a” the first time.
func personSeen(name string, first bool) string {
	r, _ := utf8.DecodeRuneInString(name)
	switch {
	case unicode.IsUpper(r):
		return name
	case first && strings.ContainsRune("aeiou", r):
		return "an " + name
	case first:
		return "a " + name
	}
	return "the " + name
}

func list(items []string) string {
	if len(items) < 2 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

func capital(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}
