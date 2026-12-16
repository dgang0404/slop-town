// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// Word slots fill from their lists, steadily, never repeat a word in a line,
// never crash on a missing list, and can be read back (word_slots.go).
func TestWordSlots(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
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
			if w == "" || strings.ContainsAny(w, "{}|") {
				t.Errorf("words-%s: bad word %q", name, w)
			}
		}
	}
}
