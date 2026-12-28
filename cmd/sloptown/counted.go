// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"regexp"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Identical things in one place are told once, counted, from the food eggs'
// version (counted.go in the simulation): a laying coop of eggs reads “You
// see five bacon eggs in the laying coop.”, and in its journal “I saw five
// bacon eggs in the laying coop.”, not the same sentence five times. A
// single thing among counted ones in the same place is “a nugget egg”.
var alikePattern = regexp.MustCompile(`^(You see|I saw) (?:the|an?) ([a-z -]+?) (in (?:the|your) [^.]+|to the [a-z]+|beside you)\.$`)

// musicPattern is a piece of music on a shop's counter (music_shop.go). Its title
// is in what's for sale, with the price, so a rack of them is told as so many.
var musicPattern = regexp.MustCompile(`^(You see|I saw) (?:the|an?) ([A-Za-z ]+?) of (.+) (to the [a-z]+|beside you)\.$`)

// sighting is a line's thing and place, or nil: the start, the thing, the place.
func sighting(line string) []string {
	line = ansi.ReplaceAllString(line, "") // A turn's news is in bold.
	if m := alikePattern.FindStringSubmatch(line); m != nil {
		return m
	}
	if m := musicPattern.FindStringSubmatch(line); m != nil && simulation.HoldsMusic(m[2]) {
		return []string{m[0], m[1], m[2], m[4]}
	}
	return nil
}

// countAlike collapses identical sightings in lines, keeping the first's place.
func countAlike(lines []string, town *simulation.Town) []string {
	if !town.CountsAlike() {
		return lines
	}
	type seen struct{ first, count int }
	alike := map[string]*seen{}
	counted := map[string]bool{} // Places that hold a counted group.
	for i, line := range lines {
		m := sighting(line)
		if m == nil {
			continue
		}
		key := m[1] + "\x00" + m[2] + "\x00" + m[3] // The same thing in the same place, “a” or “the”.
		if s := alike[key]; s != nil {
			s.count++
			counted[m[1]+"\x00"+m[3]] = true
		} else {
			alike[key] = &seen{first: i, count: 1}
		}
	}
	var out []string
	for i, line := range lines {
		m := sighting(line)
		var s *seen
		if m != nil {
			s = alike[m[1]+"\x00"+m[2]+"\x00"+m[3]]
		}
		switch {
		case m == nil || s == nil:
			out = append(out, line)
		case s.first != i:
			// Told with the first.
		case s.count > 1:
			out = append(out, m[1]+" "+simulation.CountWord(s.count)+" "+simulation.Plural(m[2])+" "+m[3]+".")
		case counted[m[1]+"\x00"+m[3]]:
			out = append(out, m[1]+" "+indefinite(m[2])+" "+m[3]+".")
		default:
			out = append(out, line)
		}
	}
	return out
}

func indefinite(name string) string {
	if strings.ContainsRune("aeiou", rune(name[0])) {
		return "an " + name
	}
	return "a " + name
}

// countAlikeText is countAlike for a scene's text, one sentence a line.
func countAlikeText(text string, town *simulation.Town) string {
	return strings.Join(countAlike(strings.Split(text, "\n"), town), "\n")
}
