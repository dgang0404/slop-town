// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Word slots fill from their lists, steadily, never repeat a word in a line,
// never crash on a missing list, and can be read back (word_slots.go).
func TestWordSlots(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	b.Region = regionEnglish // Read back as written; a Midwest town's spelling is tested below.
	b.Phrases["words-test-wet"] = "wet|damp|rain-dark|slick"
	b.Phrases["test-slot-line"] = "The pavements of {street} are {~test-wet}, {~test-wet} and {~no_such_list}."
	vars := map[string]string{"street": "Honeysuckle Row"}
	first := b.fillPhrase("test-slot-line", "", vars)
	if first != b.fillPhrase("test-slot-line", "", vars) {
		t.Fatal("the same line about the same thing changed within a day")
	}
	if strings.Contains(first, "{") || !strings.HasSuffix(first, " and no such list.") || !strings.Contains(first, "Honeysuckle Row") {
		t.Fatal(first)
	}
	words, ok := b.slotsSaid(b.Phrases["test-slot-line"], first)
	if !ok || len(words) != 3 || words[0] == words[1] || !slices.Contains(b.wordList("test-wet"), words[0]) {
		t.Fatal(first, words, ok)
	}
	b.Region = regionMidwest
	if spelled := b.fillPhrase("test-slot-line", "", vars); !strings.Contains(spelled, "sidewalks") {
		t.Fatal(spelled)
	} else if words, ok := b.slotsSaid(b.Phrases["test-slot-line"], spelled); !ok || len(words) != 3 {
		t.Fatal("a Midwest spelling isn't read back:", spelled, words)
	}
	b.Region = regionEnglish
	// Other streets, and other days, read differently in time.
	seen := map[string]bool{}
	for _, street := range []string{"A Row", "B Lane", "C Street", "D Walk", "E Hill", "F Close", "G Yard", "H Way"} {
		seen[b.fillPhrase("test-slot-line", "", map[string]string{"street": "X"})+street] = true
		seen[strings.ReplaceAll(b.fillPhrase("test-slot-line", "", map[string]string{"street": street}), street, "")] = true
	}
	if len(seen) < 3 {
		t.Fatal("the slots never varied", seen)
	}
	// The journal's wording takes the scene's words.
	said := b.fillSlotsLike("They were {~test-wet} and {~test-wet}.", "k", []string{"test-wet", "test-wet"}, words[:2])
	if said != "They were "+words[0]+" and "+words[1]+"." {
		t.Fatal(said)
	}
}

// Every word slot in the catalog has a list with words in it.
func TestEveryWordSlotHasItsList(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for id, body := range b.Phrases {
		for _, name := range slotNames(body) {
			if strings.TrimSpace(b.Phrases[wordListPrefix+name]) == "" {
				t.Errorf("%s: no words for {~%s}", id, name)
			}
		}
	}
	for _, name := range wordListNames {
		for _, w := range b.wordList(name) {
			if w == "" || strings.ContainsAny(wordSlot.ReplaceAllString(w, ""), "{}|") {
				t.Errorf("words-%s: bad word %q", name, w)
			}
			for _, inner := range slotNames(w) { // A nested slot needs its list too.
				if strings.TrimSpace(b.Phrases[wordListPrefix+inner]) == "" {
					t.Errorf("words-%s: no words for nested {~%s}", name, inner)
				}
			}
		}
	}
}

// A list's word may hold slots of its own, filled to slotDepth deep and read
// back by the journal; a thread's keep says the same word all through it.
func TestNestedWordSlots(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	b.Phrases["words-test-thing"] = "the {~test-size} mill|the old {~test-size} bridge"
	b.Phrases["words-test-size"] = "big|small|{~test-deep} odd"
	b.Phrases["words-test-deep"] = "very {~test-thing}"
	seen := map[string]bool{}
	for i := range 40 {
		line := b.fillSlots("Did you hear about {~test-thing}?", "k"+string(rune('a'+i)))
		if strings.Contains(line, "{") {
			t.Fatal("a nested slot left unfilled:", line)
		}
		if _, ok := b.slotsSaid("Did you hear about {~test-thing}?", line); !ok {
			t.Fatal("the journal can't read back a nested line:", line)
		}
		seen[line] = true
	}
	if len(seen) < 4 {
		t.Fatal("nested slots never varied:", seen)
	}
	keep := map[string]string{}
	first := b.fillSlotsKeeping("Did you hear about {~test-thing}?", "t1", keep)
	thing := keep["test-thing"]
	for i := range 10 {
		if next := b.fillSlotsKeeping("Not {~test-thing} again.", "t2"+string(rune('a'+i)), keep); next != "Not "+thing+" again." {
			t.Fatal("the thread lost its thread:", first, "/", next)
		}
	}
}

// A backslash releases the character after it, as in EDI messages, so a word
// can hold a bar, a brace or a backslash, and a released brace is never read
// as a slot however often the line is filled (owner, 24 December 2026).
func TestReleasedCharactersInWords(t *testing.T) {
	t.Parallel()
	got := splitWords(`a\|b|¯\\_(ツ)_/¯| c |\{~x\}|`)
	if len(got) != 4 || got[0] != "a|b" || got[2] != "c" || got[1] != `¯\_(ツ)_/¯` || Released(got[3]) != "{~x}" {
		t.Fatalf("%q", got)
	}
	b := &Town{Seed: 1, Phrases: map[string]string{wordListPrefix + "code": `if x \{ y() \}|\{~code\}`, wordListPrefix + "x": "{~code}"}}
	for i := range 20 {
		said := Released(b.fillSlots("Look: {~x}", fmt.Sprint(i)))
		if said != "Look: if x { y() }" && said != "Look: {~code}" {
			t.Fatalf("%q", said)
		}
	}
	if Released("plain {name}") != "plain {name}" {
		t.Fatal("unreleased text changed")
	}
}
