// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
	"strings"
)

// Identical things in one place are told once, counted (in a sized town):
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

// fPlurals are the words that end in f or fe and take ves for more than
// one; others keep their f: “roofs”, “chefs”, “cliffs”.
var fPlurals = map[string]string{
	"scarf": "scar", "shelf": "shel", "loaf": "loa", "leaf": "lea", "half": "hal", "calf": "cal",
	"wolf": "wol", "elf": "el", "thief": "thie", "sheaf": "shea", "knife": "kni", "life": "li", "wife": "wi",
}

// Plural is a thing's name for more than one: “nugget egg” to “nugget eggs”.
func Plural(name string) string {
	if head, rest, ok := strings.Cut(name, " of "); ok && head != "" {
		return Plural(head) + " of " + rest // “bags of apples”, not “bag of appleses”.
	}
	last := name[strings.LastIndexByte(name, ' ')+1:]
	if stem, ok := fPlurals[last]; ok {
		return name[:len(name)-len(last)] + stem + "ves" // “shelves”, “knives”.
	}
	switch {
	case strings.HasSuffix(name, "uy"):
		return name + "s" // “guys”.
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
