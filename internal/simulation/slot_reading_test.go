// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Every slotted line read with each word its slots can take (docs/plans/
// follow-ups.md: check every slotted word). Each slot in turn takes every
// word of its list while the line's other slots fill as usual, so every word
// is read in every line it can fill. Plain faults fail the test: a slot left
// unfilled, "a" before a vowel or "an" before a consonant, a word said twice
// running, a doubled space or a space before a stop. With SLOT_READING set to
// a file name, every filled line is written there, for reading through.
func TestEverySlottedLineReads(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	var out strings.Builder
	ids := slices.Sorted(func(yield func(string) bool) {
		for id := range b.Phrases {
			if !yield(id) {
				return
			}
		}
	})
	lines := 0
	for _, id := range ids {
		bodies := strings.Split(b.Phrases[id], "|") // A list's words, or a line's choices, each read on its own.
		for _, body := range bodies {
			slots := wordSlot.FindAllStringSubmatchIndex(body, -1)
			if len(slots) == 0 {
				continue
			}
			lines++
			fmt.Fprintf(&out, "\n%s: %s\n", id, strings.TrimSpace(body))
			for s, at := range slots {
				name := body[at[2]:at[3]]
				if b.Phrases[wordListPrefix+name] == "" { // Otherwise the slot says its list's own name.
					t.Errorf("%s: {~%s} has no list loaded", id, name)
				}
				for w, word := range b.wordList(name) {
					line := body[:at[0]] + word + body[at[1]:]
					filled := readable(b.fillSlots(line, fmt.Sprintf("read/%s/%d/%d", id, s, w)))
					fmt.Fprintf(&out, "  {~%s} %s\n", name, filled)
					if fault := slotFault(filled); fault != "" {
						t.Errorf("%s, {~%s} = %q: %s: %s", id, name, word, fault, filled)
					}
				}
			}
		}
	}
	t.Logf("%d slotted lines read", lines)
	if path := os.Getenv("SLOT_READING"); path != "" {
		if err := os.WriteFile(path, []byte(out.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

var (
	otherSlot = regexp.MustCompile(`\{[a-z][a-z0-9_:-]*\}`)
	aBefore   = regexp.MustCompile(`(?i)\b(a) ([aeiou]\w*)`)
	anBefore  = regexp.MustCompile(`(?i)\b(an) ([bcdfgjklmnpqrstvwxyz]\w*)`)
)

// readable shows the slots filled from outside (a name, a place) as
// [name], so a reader sees where they go.
func readable(s string) string {
	return otherSlot.ReplaceAllStringFunc(s, func(m string) string { return "[" + strings.Trim(m, "{}") + "]" })
}

// slotFault is a plain fault in a filled line, or "".
func slotFault(s string) string {
	switch {
	case strings.Contains(s, "{~"):
		return "a slot left unfilled"
	case strings.Contains(s, "  "):
		return "a doubled space"
	case strings.Contains(s, " .") || strings.Contains(s, " ,") || strings.Contains(s, " ?"):
		return "a space before a stop"
	}
	for _, m := range aBefore.FindAllStringSubmatch(s, -1) {
		if !anException(m[2]) {
			return "\"a\" before a vowel"
		}
	}
	for _, m := range anBefore.FindAllStringSubmatch(s, -1) {
		if !strings.HasPrefix(strings.ToLower(m[2]), "h") || !anException(m[2]) {
			return "\"an\" before a consonant"
		}
	}
	words := strings.Fields(strings.ToLower(s))
	for i := 1; i < len(words); i++ {
		w := strings.Trim(words[i], ".,!?;:\"'()[]")
		if w != "" && w == strings.Trim(words[i-1], ".,!?;:\"'()[]") && !strings.ContainsAny(words[i-1], ".,!?;:") && w != "bye" && w != "go" && w != "no" && w != "very" && w != "on" {
			return "a word said twice running"
		}
	}
	return ""
}

// anException is a word whose sound doesn't follow its first letter: "a
// unicorn", "a one-off", "an hour", "an honest".
func anException(w string) bool {
	w = strings.ToLower(w)
	for _, p := range []string{"uni", "use", "usu", "uto", "one", "once", "eu", "ewe", "hour", "honest", "honour", "heir"} {
		if strings.HasPrefix(w, p) {
			return true
		}
	}
	return false
}
