// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"unicode"
)

// What may not be typed, where words can be typed at all: only among several
// players (owner, 27 December 2026; the single-player game takes none,
// cmd/sloptown/typed_off.go). A line that can't be said costs nothing, and
// nothing's kept of it.
//   - Slurs are refused always, whatever packs there are (owner, 27 December 2026).
//   - Swear words are refused without a pack that allows rough talk (owner,
//     24 December 2026). With one it's a line like any other.
// The lists are here and not in the word lists, so no pack can empty them.

// slurStems are kept with each letter thirteen along, so the file isn't a
// page of them.
var slurStems = func() []string {
	stems := []string{"avttre", "avttn", "snttbg", "sntbg", "xvxr", "fcvp", "jrgonpx", "cnxv", "genaal", "furznyr", "ergneq", "ergneqrq", "enturnq", "gbjryurnq", "ornare", "tbbx", "tbyyvjbt", "qnexvr", "wvtnobb", "cvxrl", "tlcb", "cbynpx", "zbatbybvq"}
	for i, stem := range stems {
		stems[i] = strings.Map(func(r rune) rune { return 'a' + (r-'a'+13)%26 }, stem)
	}
	return stems
}()

var slurEnds = []string{"", "s", "z", "es"}

// swearStems are refused as words of their own, or with one of swearEnds.
// They're whole words so that a name or a place with one inside it is let be.
var swearStems = []string{"fuck", "motherfuck", "shit", "bullshit", "shite", "cunt", "twat", "wank", "bastard", "bitch", "arsehole", "asshole", "dickhead", "bollock", "piss", "whore", "slut", "cocksuck"}

var swearEnds = []string{"", "s", "es", "ed", "er", "ers", "in", "ing", "y", "ty", "ter", "head", "heads", "off"}

var typedLookalikes = strings.NewReplacer("0", "o", "1", "i", "!", "i", "3", "e", "4", "a", "@", "a", "5", "s", "$", "s", "7", "t")

// swears reports whether typed words have a swear word in them: spelt out,
// drawn out, spaced out, starred, or with figures for letters.
func swears(said string) bool { return typedAny(said, swearStems, swearEnds) }

func slurs(said string) bool { return typedAny(said, slurStems, slurEnds) }

func typedAny(said string, stems, ends []string) bool {
	is := func(word string) bool { return typedAs(word, stems, ends) }
	words := strings.Fields(strings.ToLower(said))
	spaced := "" // Letters typed one at a time: "s o".
	for _, word := range append(words, "") {
		if letters := lettersOf(typedLookalikes.Replace(word)); len([]rune(letters)) == 1 {
			spaced += letters
			continue
		}
		if is(spaced) || is(lettersOf(word)) || is(lettersOf(typedLookalikes.Replace(strings.TrimRight(word, "!")))) || starredOut(word, stems, ends) {
			return true
		}
		spaced = ""
	}
	return false
}

// starredOut is one of the words with stars for some of its letters.
func starredOut(word string, stems, ends []string) bool {
	word = strings.TrimFunc(word, func(r rune) bool { return r != '*' && !unicode.IsLetter(r) })
	if !strings.Contains(word, "*") || lettersOf(word) == "" || strings.HasPrefix(word, "*") && strings.HasSuffix(word, "*") { // *Like this* is only stress.
		return false
	}
	return slices.ContainsFunc(stems, func(stem string) bool {
		return slices.ContainsFunc(ends, func(end string) bool {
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

func typedAs(word string, stems, ends []string) bool {
	if word == "" {
		return false
	}
	once := squeezed(word)
	return slices.ContainsFunc(stems, func(stem string) bool {
		return slices.ContainsFunc(ends, func(end string) bool {
			return word == stem+end || len(word) > len(stem+end) && once == squeezed(stem+end)
		})
	})
}

// squeezed has each run of a letter down to one, for words drawn out.
func squeezed(word string) string { return string(slices.Compact([]rune(word))) }

// mayNotType is why someone's own words can't be said in this town, or "".
func (b *Town) mayNotType(said string) string {
	switch {
	case b.ContentVersion < typedWordsVersion:
		return ""
	case slurs(said):
		return b.phrase("fail-typed-slur", "That's a word for hurting people, and it isn't said here. You still have your line.")
	case !b.roughTalk() && swears(said):
		return b.phrase("fail-typed-swear", "This town keeps its talk clean, so that can't be said. Try it another way; you still have your line.")
	}
	return ""
}
