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
//   - Nested (follow-ups.md, part 4): a list's word may hold {~list} slots
//     of its own, filled in turn, to slotDepth lists deep, so a line that
//     comes up often reads differently from one time to the next. Deeper
//     than that, a slot says its list's name.
//   - Kept within a thread: a conversation's lines can share a keep, so the
//     same list says the same word all through it and the talk holds
//     together ("the mill" stays the mill).

// slotDepth is how many lists deep a slot's word may hold slots of its own.
const slotDepth = 3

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
	words := splitWords(b.Phrases[wordListPrefix+name])
	if len(words) == 0 {
		return []string{strings.ReplaceAll(name, "_", " ")}
	}
	return words
}

// hasWordList reports whether the catalog has words for a list, so a line
// built only from it isn't offered as the list's own name.
func (b *Town) hasWordList(name string) bool {
	return len(splitWords(b.Phrases[wordListPrefix+name])) > 0
}

// releaseChar makes the character after it itself, as the release character
// does in EDI messages: a list's words are parted by bars, so a word holding
// one writes it \|, and a brace \{ or \}, and a backslash itself \\
// (owner, 24 December 2026, for text faces such as ¯\_(ツ)_/¯). A released
// brace is never read as a slot, however often the line is filled: it's held
// as a stand-in (releasedOpen, releasedClose) until the words leave the town,
// and each screen gives it back as a brace with Released. So a pack can show
// code, {x} and all (docs/content-packs.md, "A bar or a brace in a word").
const releaseChar = '\\'

// The stand-ins for a released brace, from Unicode's private use area, which
// no word of its own holds.
const (
	releasedOpen  = '\uE000'
	releasedClose = '\uE001'
)

// Released is text with each released brace given back, for a screen to
// show: the one step every adapter takes before words reach a reader.
func Released(text string) string {
	if !strings.ContainsAny(text, string([]rune{releasedOpen, releasedClose})) {
		return text
	}
	return strings.NewReplacer(string(releasedOpen), "{", string(releasedClose), "}").Replace(text)
}

// splitWords parts a list's body at each bar not released, and releases the rest.
func splitWords(body string) []string {
	var words []string
	var w strings.Builder
	release := false
	end := func() {
		if s := strings.TrimSpace(w.String()); s != "" {
			words = append(words, s)
		}
		w.Reset()
	}
	for _, r := range body {
		switch {
		case release && r == '{':
			w.WriteRune(releasedOpen)
			release = false
		case release && r == '}':
			w.WriteRune(releasedClose)
			release = false
		case release:
			w.WriteRune(r)
			release = false
		case r == releaseChar:
			release = true
		case r == '|':
			end()
		default:
			w.WriteRune(r)
		}
	}
	end()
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
	return b.fillSlotsKept(text, key, picks, nil, 0)
}

// fillSlotsKeeping fills a line's slots, taking a list's word from keep
// where a line before it in the thread already said one, and adding its own.
func (b *Town) fillSlotsKeeping(text, key string, keep map[string]string) string {
	return b.fillSlotsKept(text, key, nil, keep, 0)
}

func (b *Town) fillSlotsKept(text, key string, picks map[string][]string, keep map[string]string, depth int) string {
	if !strings.Contains(text, "{~") {
		return text
	}
	used := map[string][]int{}
	n := 0
	return wordSlot.ReplaceAllStringFunc(text, func(slot string) string {
		name := slot[2 : len(slot)-1]
		if depth >= slotDepth {
			return strings.ReplaceAll(name, "_", " ") // Too deep: the list's own name.
		}
		if w, ok := keep[name]; ok && len(used[name]) == 0 {
			used[name] = append(used[name], -1)
			if picks != nil {
				picks[slot] = append(picks[slot], w)
			}
			return w
		}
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
		word := b.fillSlotsKept(words[pick], key+"/"+name, nil, keep, depth+1) // Its own slots, if any.
		if keep != nil {
			if _, ok := keep[name]; !ok {
				keep[name] = word
			}
		}
		if picks != nil {
			picks[slot] = append(picks[slot], word)
		}
		return word
	})
}

// slotWordPattern is a pattern for a list's word as it could be said: its
// own slots any word of theirs, to slotDepth deep.
func (b *Town) slotWordPattern(word string, depth int) string {
	if !strings.Contains(word, "{~") {
		return regexp.QuoteMeta(word)
	}
	var re strings.Builder
	last := 0
	for _, m := range wordSlot.FindAllStringSubmatchIndex(word, -1) {
		re.WriteString(regexp.QuoteMeta(word[last:m[0]]))
		name := word[m[2]:m[3]]
		if depth+1 >= slotDepth {
			re.WriteString(regexp.QuoteMeta(strings.ReplaceAll(name, "_", " ")))
		} else {
			inner := b.wordList(name)
			alts := make([]string, len(inner))
			for k, w := range inner {
				alts[k] = b.slotWordPattern(w, depth+1)
			}
			re.WriteString("(?:" + strings.Join(alts, "|") + ")")
		}
		last = m[1]
	}
	re.WriteString(regexp.QuoteMeta(word[last:]))
	return re.String()
}

// loadSlotLists reads every word list a loaded line names, and the lists
// those lists name in turn, so a new line's lists load without being added to
// wordListNames by hand. A list the catalog lacks stays out: its slot says the
// list's own name, as wordList does.
func (b *Town) loadSlotLists(pattern func(string) (string, error)) {
	queue := make([]string, 0, len(b.Phrases))
	for _, body := range b.Phrases {
		queue = append(queue, body)
	}
	for len(queue) > 0 {
		body := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		for _, name := range slotNames(body) {
			id := wordListPrefix + name
			if _, ok := b.Phrases[id]; ok {
				continue
			}
			if list, err := pattern(id); err == nil {
				b.Phrases[id] = list
				queue = append(queue, list)
			}
		}
	}
}

// saidAs reports whether text is the catalog line id as it could have been
// said on any day, whichever words its word slots drew. A line with no word
// slot must match as it is said, so "You are in the {workplace}." isn't taken
// for every place.
// SaidAs reports whether text is the line id as said, whichever words its
// slots drew, for the terminal to know a line whose words vary.
func (b *Town) SaidAs(id, text string) bool { return b != nil && b.saidAs(id, text) }

func (b *Town) saidAs(id, text string) bool {
	switch body := b.Phrases[id]; {
	case body == "":
		return false
	case !strings.Contains(body, "{~"): // Only word slots vary; the rest is matched as the line is said.
		return text == b.phrase(id, body)
	default:
		return b.slotMatcher(body).MatchString(text)
	}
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
	return b.slotMatcherSpelled(template, false)
}

// slotMatcherSpelled is slotMatcher that, spelled, also knows a line and its
// words as a Midwest speaker spells them (region.go).
func (b *Town) slotMatcherSpelled(template string, spell bool) *regexp.Regexp {
	sp := func(s string) string {
		if spell {
			return b.spelled(s, regionMidwest)
		}
		return s
	}
	var re strings.Builder
	re.WriteString("^")
	rest := template
	for {
		i := strings.IndexByte(rest, '{')
		j := strings.IndexByte(rest[max(i, 0):], '}')
		if i < 0 || j < 0 {
			break
		}
		re.WriteString(regexp.QuoteMeta(sp(rest[:i])))
		slot := rest[i : i+j+1]
		if m := wordSlot.FindStringSubmatch(slot); m != nil {
			words := b.wordList(m[1])
			quoted := make([]string, len(words))
			for k, w := range words {
				quoted[k] = b.slotWordPattern(w, 0)
				if s := sp(w); s != w && !strings.Contains(w, "{") { // A slot's own name stays.
					quoted[k] += "|" + b.slotWordPattern(s, 0)
				}
			}
			re.WriteString("(" + strings.Join(quoted, "|") + ")")
		} else {
			re.WriteString("(?:.+?)")
		}
		rest = rest[i+j+1:]
	}
	re.WriteString(regexp.QuoteMeta(sp(rest)) + "$")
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
		return nil, template == said || b.spelledTemplate(template) == said
	}
	m := b.slotMatcher(template).FindStringSubmatch(said)
	if m == nil && b.region() == regionMidwest { // Said with a Midwest spelling (region.go).
		m = b.slotMatcherSpelled(template, true).FindStringSubmatch(said)
	}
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
