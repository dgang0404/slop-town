// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
	"strings"
)

// Identical things in one place are told once, counted (from foodEggVersion):
// a laying coop of eggs reads “You see three nugget eggs in the laying coop.”,
// not the same sentence three times.

var countWords = []string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve"}

// CountWord is a small number in words: “three”.
func CountWord(n int) string {
	if n >= 0 && n < len(countWords) {
		return countWords[n]
	}
	return strconv.Itoa(n)
}

// Plural is a thing's name for more than one: “nugget egg” to “nugget eggs”.
func Plural(name string) string {
	switch {
	case strings.HasSuffix(name, "s"), strings.HasSuffix(name, "x"), strings.HasSuffix(name, "ch"), strings.HasSuffix(name, "sh"):
		return name + "es"
	case strings.HasSuffix(name, "y") && !strings.HasSuffix(name, "ey") && !strings.HasSuffix(name, "ay") && !strings.HasSuffix(name, "oy"):
		return name[:len(name)-1] + "ies"
	}
	return name + "s"
}

// CountsAlike reports whether identical things in one place are told once,
// counted, and any of them taken when one is asked for.
func (b *Town) CountsAlike() bool { return b != nil && b.laysEggs() }
