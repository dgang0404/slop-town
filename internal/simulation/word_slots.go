// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// Word slots (docs/plans/richer-words.md, "Slots for every kind of word" and
// "As many slots as the game can take"). A catalog line can hold {~list}
// slots alongside its {name} ones: "The pavements of {street} are still
// {~wet}." Each is filled with a word from the catalog's word list
// words-LIST, a phrase whose body is the words split by "|", so packs add to
// or replace a list as they do any phrase.
//   - Never crashing: a slot whose list is missing or empty says the list's
//     own name, with _ for spaces, so a line always reads.
//   - Steady: the pick is seeded for the line, its other slots' values and
//     the day, so a replay reads the same, and the same line about the same
//     thing reads the same all day.
//   - Never the same word twice in one line from one list.

// wordSlot matches a {~list} slot.
var wordSlot = regexp.MustCompile(`\{~([a-z0-9_-]+)\}`)

// wordListPrefix names a word list's phrase.
const wordListPrefix = "words-"

// wordListNames are the catalog's word lists (words-NAME), loaded with the
// other phrases.
var wordListNames = []string{
	// The mood lines (mood_words.go).
	"quiet", "heavy", "slow", "hole", "a_little", "moment", "fool", "out_of_sorts", "jaw", "very_much", "worn", "worn_thin", "corner", "familiar", "big", "empty", "knot", "wrong", "low", "sadness", "flat", "colour", "kindness", "whole", "warmth", "at_ease", "lighter", "good", "chatty", "smile", "content", "well_enough", "fine",
	// The mood looks (mood_words.go).
	"red-rimmed", "staring", "slowly", "edges", "hunted", "restless", "short", "sharp", "sag", "tired", "passes", "talk", "button", "quick", "wary", "heaviness", "long", "blank", "soft", "company", "fond", "easy", "unhurried", "humming", "cheerful", "laugh", "lively", "grin", "calm", "small", "glows", "movement",
	// The sky and season lines (weather.go).
	"weak_tea", "dark", "thick", "salt", "wet", "grey", "come", "bright", "running", "bite", "pencil", "light", "patient", "signal", "high", "warm", "lunch", "stillness", "hard", "steams", "gold", "turns", "chimneys", "blue", "yellow", "weathervane", "cool", "halo", "laughing", "close", "sure", "blossom", "window_boxes", "green", "all_at_once", "screaming", "shiny", "gathered", "quicker", "steam", "washing",
}

func wordListIDs() []string {
	ids := make([]string, len(wordListNames))
	for i, name := range wordListNames {
		ids[i] = wordListPrefix + name
	}
	return ids
}

// wordList is a list's words, or its own name when the catalog has none.
func (b *Town) wordList(name string) []string {
	var words []string
	for w := range strings.SplitSeq(b.Phrases[wordListPrefix+name], "|") {
		if w = strings.TrimSpace(w); w != "" {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return []string{strings.ReplaceAll(name, "_", " ")}
	}
	return words
}

// slotDay is the day a line's words hold for.
func (b *Town) slotDay() int64 {
	if b.MinuteClock {
		return townDay(b.now)
	}
	return 0
}

// slotKey is what a line's picks are seeded on: the line, its filled values
// and the day.
func (b *Town) slotKey(id string, vars map[string]string) string {
	keys := make([]string, 0, len(vars))
	for k := range vars {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var key strings.Builder
	key.WriteString(id)
	for _, k := range keys {
		key.WriteString("|" + vars[k])
	}
	fmt.Fprintf(&key, "|%d", b.slotDay())
	return key.String()
}

// fillSlots puts a word from its list in each {~list} slot, seeded on key.
func (b *Town) fillSlots(text, key string) string { return b.fillSlotsRecording(text, key, nil) }
func (b *Town) fillSlotsRecording(text, key string, picks map[string][]string) string {
	if !strings.Contains(text, "{~") {
		return text
	}
	used := map[string][]int{}
	n := 0
	return wordSlot.ReplaceAllStringFunc(text, func(slot string) string {
		name := slot[2 : len(slot)-1]
		words := b.wordList(name)
		pick := int(seededSample(b.Seed, "slot/"+key+"/"+name, uint64(n)) % uint64(len(words)))
		n++
		for range words { // A word once in a line, if the list has others.
			if !slices.Contains(used[name], pick) {
				break
			}
			pick = (pick + 1) % len(words)
		}
		used[name] = append(used[name], pick)
		if picks != nil {
			picks[slot] = append(picks[slot], words[pick])
		}
		return words[pick]
	})
}

// slotNames are the lists a line's slots draw on, in order.
func slotNames(text string) []string {
	var names []string
	for _, m := range wordSlot.FindAllStringSubmatch(text, -1) {
		names = append(names, m[1])
	}
	return names
}

// slotMatcher is a pattern that matches a line as it could be said: each
// {~list} slot any word of its list, each {name} slot anything.
func (b *Town) slotMatcher(template string) *regexp.Regexp {
	var re strings.Builder
	re.WriteString("^")
	rest := template
	for {
		i := strings.IndexByte(rest, '{')
		j := strings.IndexByte(rest[max(i, 0):], '}')
		if i < 0 || j < 0 {
			break
		}
		re.WriteString(regexp.QuoteMeta(rest[:i]))
		slot := rest[i : i+j+1]
		if m := wordSlot.FindStringSubmatch(slot); m != nil {
			words := b.wordList(m[1])
			quoted := make([]string, len(words))
			for k, w := range words {
				quoted[k] = regexp.QuoteMeta(w)
			}
			re.WriteString("(" + strings.Join(quoted, "|") + ")")
		} else {
			re.WriteString("(?:.+?)")
		}
		rest = rest[i+j+1:]
	}
	re.WriteString(regexp.QuoteMeta(rest) + "$")
	if m, ok := slotMatchers.Load(re.String()); ok {
		return m.(*regexp.Regexp)
	}
	m := regexp.MustCompile(re.String())
	slotMatchers.Store(re.String(), m)
	return m
}

// slotMatchers are the patterns made so far, by their source.
var slotMatchers sync.Map

// slotsSaid are the words a said line's slots hold, if it is the template.
func (b *Town) slotsSaid(template, said string) ([]string, bool) {
	if !strings.Contains(template, "{~") {
		return nil, template == said
	}
	m := b.slotMatcher(template).FindStringSubmatch(said)
	if m == nil {
		return nil, false
	}
	return m[1:], true
}

// fillSlotsLike fills a template's slots with the words another wording of
// the same thing used, list by list, so the journal remembers the words the
// scene said; any slot left over is seeded as usual.
func (b *Town) fillSlotsLike(template, key string, names, words []string) string {
	given := map[string][]string{}
	for i, name := range names {
		if i < len(words) {
			given[name] = append(given[name], words[i])
		}
	}
	text := wordSlot.ReplaceAllStringFunc(template, func(slot string) string {
		name := slot[2 : len(slot)-1]
		if ws := given[name]; len(ws) > 0 {
			given[name] = ws[1:]
			return ws[0]
		}
		return slot
	})
	return b.fillSlots(text, key)
}
