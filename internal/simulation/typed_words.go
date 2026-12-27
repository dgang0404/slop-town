// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"unicode"
)

// What may not be typed (owner, 24 December 2026): without a pack that allows
// rough talk, a line with a swear word in it is refused before it's said. It
// costs nothing, and nothing's kept of it. With the pack it's a line like any
// other. The list is here and not in the word lists, so no pack can empty it.

// swearStems are refused as words of their own, or with one of swearEnds.
// They're whole words so that a name or a place with one inside it is let be.
var swearStems = []string{"fuck", "motherfuck", "shit", "bullshit", "shite", "cunt", "twat", "wank", "bastard", "bitch", "arsehole", "asshole", "dickhead", "bollock", "piss", "whore", "slut", "cocksuck"}

var swearEnds = []string{"", "s", "es", "ed", "er", "ers", "in", "ing", "y", "ty", "ter", "head", "heads", "off"}

var typedLookalikes = strings.NewReplacer("0", "o", "1", "i", "!", "i", "3", "e", "4", "a", "@", "a", "5", "s", "$", "s", "7", "t")

// swears reports whether typed words have a swear word in them: spelt out,
// drawn out, spaced out, starred, or with figures for letters.
func swears(said string) bool {
	words := strings.Fields(strings.ToLower(said))
	spaced := "" // Letters typed one at a time: "s o".
	for _, word := range append(words, "") {
		if letters := lettersOf(typedLookalikes.Replace(word)); len([]rune(letters)) == 1 {
			spaced += letters
			continue
		}
		if isSwear(spaced) || isSwear(lettersOf(word)) || isSwear(lettersOf(typedLookalikes.Replace(strings.TrimRight(word, "!")))) || starredSwear(word) {
			return true
		}
		spaced = ""
	}
	return false
}

// starredSwear is a swear word with stars for some of its letters.
func starredSwear(word string) bool {
	word = strings.TrimFunc(word, func(r rune) bool { return r != '*' && !unicode.IsLetter(r) })
	if !strings.Contains(word, "*") || lettersOf(word) == "" || strings.HasPrefix(word, "*") && strings.HasSuffix(word, "*") { // *Like this* is only stress.
		return false
	}
	return slices.ContainsFunc(swearStems, func(stem string) bool {
		return slices.ContainsFunc(swearEnds, func(end string) bool {
			whole := stem + end
			if len(whole) != len(word) {
				return false
			}
			for i := range len(word) {
				if word[i] != '*' && word[i] != whole[i] {
					return false
				}
			}
			return true
		})
	})
}

func lettersOf(word string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) {
			return r
		}
		return -1
	}, word)
}

func isSwear(word string) bool {
	if word == "" {
		return false
	}
	once := squeezed(word)
	return slices.ContainsFunc(swearStems, func(stem string) bool {
		return slices.ContainsFunc(swearEnds, func(end string) bool {
			return word == stem+end || len(word) > len(stem+end) && once == squeezed(stem+end)
		})
	})
}

// squeezed has each run of a letter down to one, for words drawn out.
func squeezed(word string) string { return string(slices.Compact([]rune(word))) }

// mayType reports whether someone's own words can be said in this town.
func (b *Town) mayType(said string) bool { return b.roughTalk() || !swears(said) }
