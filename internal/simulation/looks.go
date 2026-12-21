// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// How someone looks (owner, 20 December 2026): the same parts for everyone,
// each a seeded pick from the words, the same for life. The player can pick
// any of theirs in the new game, and what they pick is what everybody sees.
// No part says or hints how someone identifies.

// LookParts are the parts of a look, in the order they're told.
// Height, skin, voice, hands, arms and legs and a second thing people notice
// came with maximum slots (owner, 20 December 2026); a town saved before has
// no words for them, and they're left out of it.
func LookParts() []string {
	return []string{"height", "build", "hair", "face", "eyes", "skin", "voice", "hands", "limbs", "mark", "mark2", "carriage"}
}

// lookOf is the catalog's part a part draws on: the second thing people
// notice is another of the first's lines.
// markTries is how many seeded draws the second thing people notice gets to
// find a line other than the first's.
const markTries = 8

func lookOf(part string) string {
	if part == "mark2" {
		return "mark"
	}
	return part
}

// Of a child only these are told.
var childLook = []string{"hair", "eyes"}

// lookPart is one part of how someone looks, in a sentence.
func (b *Town) lookPart(id, part string) string {
	if id == b.playerID() {
		if asked := b.asked().Look[part]; asked != "" {
			return asked
		}
	}
	key := "closer-" + lookOf(part)
	if b.isChild(id) {
		key += "-child"
	}
	m := wordMoment{person: id, key: id, tick: b.now, stable: true}
	said := b.lineAt(key, "", nil, m)
	if part == "mark2" && said != "" { // Another of the first's lines, never the same one.
		first := said
		for try := 2; try < markTries && said == first; try++ {
			m.key = fmt.Sprintf("%s/%d", id, try)
			said = b.lineAt(key, "", nil, m)
		}
		if said == first {
			return ""
		}
	}
	if said == "" {
		if len(plainLooks[part]) == 0 { // A part this town has no words for.
			return ""
		}
		return plainLooks[part][seededSample(b.Seed, "look/"+part+"/"+id, 0)%uint64(len(plainLooks[part]))]
	}
	// The seed flips the line's words as a player could, the same for life.
	if flip := b.lookFlip(part, said); flip != "" {
		var picks map[string][]string
		if tracing() {
			picks = map[string][]string{}
		}
		said = b.fillSlotsRecording(flip, "look/"+part+"/"+id, picks)
		if picks != nil {
			b.traceWords(lookFlipPrefix+part, flip, nil, picks)
		}
	}
	return said
}

// Flipping a look's words (owner, 20 December 2026: "flip through the slots
// … with the directional pad and select the slot the user wants"). A line of
// closer.sql can have a flip pattern in look_flips.sql: the same line with a
// {~list} slot where a word can be another of its list. Each part's patterns
// are one phrase, look-flips-PART, split by |, so a pack adds to or replaces
// them as it does a word list. The lines themselves stay plain, as slot words
// must, and a line with no pattern stays as it is.

const lookFlipPrefix = "look-flips-"

func lookFlipIDs() []string {
	var ids []string
	for _, part := range LookParts() {
		if lookOf(part) == part {
			ids = append(ids, lookFlipPrefix+part)
		}
	}
	return ids
}

// loadLookLists reads the word lists the flip patterns name, so a pack's
// pattern can bring lists of its own. A town saved before them has none.
func (b *Town) loadLookLists(pattern func(string) (string, error)) {
	for _, part := range LookParts() {
		for _, flip := range b.lookFlips(part) {
			for _, name := range slotNames(flip) {
				if _, ok := b.Phrases[wordListPrefix+name]; ok {
					continue
				}
				if body, err := pattern(wordListPrefix + name); err == nil {
					b.Phrases[wordListPrefix+name] = body
				}
			}
		}
	}
}

// lookFlips are a part's flip patterns, in the catalog's order.
func (b *Town) lookFlips(part string) []string {
	var flips []string
	for flip := range strings.SplitSeq(b.Phrases[lookFlipPrefix+lookOf(part)], "|") {
		if flip = strings.TrimSpace(flip); strings.Contains(flip, "{~") {
			flips = append(flips, flip)
		}
	}
	return flips
}

// lookFlip is the pattern a part's line is one form of, or "".
func (b *Town) lookFlip(part, said string) string {
	for _, flip := range b.lookFlips(part) {
		if _, ok := b.lookWordsIn(flip, said); ok {
			return flip
		}
	}
	return ""
}

// lookWordsIn are the places in a pattern's lists of the words a line has in
// its slots, if the line is a form of the pattern. Capitals don't matter, so
// a typed line is found too.
func (b *Town) lookWordsIn(flip, said string) ([]int, bool) {
	var re strings.Builder
	re.WriteString("(?i)^")
	var lists [][]string
	rest := flip
	for {
		loc := wordSlot.FindStringSubmatchIndex(rest)
		if loc == nil {
			break
		}
		re.WriteString(regexp.QuoteMeta(rest[:loc[0]]))
		words := b.wordList(rest[loc[2]:loc[3]])
		lists = append(lists, words)
		quoted := make([]string, len(words))
		for i, w := range words {
			quoted[i] = regexp.QuoteMeta(w)
		}
		re.WriteString("(" + strings.Join(quoted, "|") + ")")
		rest = rest[loc[1]:]
	}
	re.WriteString(regexp.QuoteMeta(rest) + "$")
	m := b.lookMatcher(re.String()).FindStringSubmatch(said)
	if m == nil {
		return nil, false
	}
	at := make([]int, len(lists))
	for i, words := range lists {
		at[i] = slices.IndexFunc(words, func(w string) bool { return strings.EqualFold(w, m[i+1]) })
	}
	return at, true
}

func (b *Town) lookMatcher(source string) *regexp.Regexp {
	if m, ok := slotMatchers.Load(source); ok {
		return m.(*regexp.Regexp)
	}
	m := regexp.MustCompile(source)
	slotMatchers.Store(source, m)
	return m
}

// lookSaid fills a pattern's slots with the words at those places in its lists.
func (b *Town) lookSaid(flip string, at []int) string {
	n := 0
	return wordSlot.ReplaceAllStringFunc(flip, func(slot string) string {
		words := b.wordList(slot[2 : len(slot)-1])
		i := 0
		if n < len(at) {
			i = (at[n]%len(words) + len(words)) % len(words)
		}
		n++
		return words[i]
	})
}

// LookSlot is a word in a look's line that can be flipped, and the line with
// the word before it and after it in its list.
type LookSlot struct {
	Word, Back, On string
	Of             int // How many words it can be.
}

// LookBook is what the new game offers for a look: each part's lines, and
// the words in them that can be flipped.
type LookBook struct {
	Lines map[string][]string
	b     *Town
}

// LookBookFrom reads the lines and their flips from the catalog that pattern reads.
func LookBookFrom(pattern func(string) (string, error)) (LookBook, error) {
	b := &Town{}
	if err := b.loadWords(pattern); err != nil {
		return LookBook{}, err
	}
	b.Phrases = map[string]string{}
	for _, id := range lookFlipIDs() {
		if body, err := pattern(id); err == nil { // An older catalog has none: the lines stay as they are.
			b.Phrases[id] = body
		}
	}
	b.loadLookLists(pattern)
	lines := map[string][]string{}
	for _, part := range LookParts() {
		for _, w := range b.Words["{phrase:closer-"+lookOf(part)+"}"] {
			if len(w.Tags) == 0 && !slices.Contains(lines[part], w.Word) {
				lines[part] = append(lines[part], w.Word)
			}
		}
	}
	return LookBook{Lines: lines, b: b}, nil
}

// Line is which of a part's lines said is a form of, as the catalog has
// it, or -1. A line that's one of them exactly, but for capitals, is it.
func (k LookBook) Line(part, said string) int {
	said = strings.TrimSpace(said)
	for i, line := range k.Lines[part] {
		if strings.EqualFold(line, said) {
			return i
		}
	}
	for i, line := range k.Lines[part] {
		if flip := k.b.lookFlip(part, line); flip != "" {
			if _, ok := k.b.lookWordsIn(flip, said); ok {
				return i
			}
		}
	}
	return -1
}

// Said is said as the catalog spells it: the line, or the form of it with
// the words in said.
func (k LookBook) Said(part, said string) string {
	i := k.Line(part, said)
	if i < 0 {
		return ""
	}
	line := k.Lines[part][i]
	if flip := k.b.lookFlip(part, line); flip != "" {
		if at, ok := k.b.lookWordsIn(flip, said); ok {
			return k.b.lookSaid(flip, at)
		}
	}
	return line
}

// Slots are the words in said that can be flipped, in order.
func (k LookBook) Slots(part, said string) []LookSlot {
	i := k.Line(part, said)
	if i < 0 {
		return nil
	}
	flip := k.b.lookFlip(part, k.Lines[part][i])
	at, ok := k.b.lookWordsIn(flip, said)
	if !ok {
		return nil
	}
	var slots []LookSlot
	for n, name := range slotNames(flip) {
		words := k.b.wordList(name)
		turned := func(by int) string {
			next := slices.Clone(at)
			next[n] += by
			return k.b.lookSaid(flip, next)
		}
		slots = append(slots, LookSlot{Word: words[at[n]], Back: turned(-1), On: turned(1), Of: len(words)})
	}
	return slots
}

// Any is one of a part's lines, with its words flipped at random as well:
// draw is any random number source, such as rand.IntN.
func (k LookBook) Any(part string, draw func(int) int) string {
	lines := k.Lines[part]
	if len(lines) == 0 {
		return ""
	}
	line := lines[draw(len(lines))]
	flip := k.b.lookFlip(part, line)
	if flip == "" {
		return line
	}
	var at []int
	for _, name := range slotNames(flip) {
		at = append(at, draw(len(k.b.wordList(name))))
	}
	return k.b.lookSaid(flip, at)
}

// looks is all of it.
func (b *Town) looks(id string) []string {
	parts := LookParts()
	if b.isChild(id) {
		parts = childLook
	}
	var said []string
	for _, part := range parts {
		if line := b.lookPart(id, part); line != "" {
			said = append(said, line)
		}
	}
	return said
}

// LookWords are the sentences the player can pick from for each part, from
// the catalog that pattern reads.
func LookWords(pattern func(string) (string, error)) (map[string][]string, error) {
	b := &Town{}
	if err := b.loadWords(pattern); err != nil {
		return nil, err
	}
	words := map[string][]string{}
	for _, part := range LookParts() {
		for _, w := range b.Words["{phrase:closer-"+lookOf(part)+"}"] {
			if len(w.Tags) == 0 && !slices.Contains(words[part], w.Word) {
				words[part] = append(words[part], w.Word)
			}
		}
	}
	return words, nil
}

func validLook(look map[string]string) bool {
	for part, said := range look {
		if !slices.Contains(LookParts(), part) || said == "" || strings.ContainsAny(said, "{}") || !plainText(said, 120) {
			return false
		}
	}
	return true
}

// plainLooks are for a town saved before closer.sql had these words.
var plainLooks = map[string][]string{
	"build":    {"Tall, and stoops a little in doorways.", "Short and square, and stands very solidly.", "Slight, and takes up very little room.", "Of middling height, with a straight back."},
	"hair":     {"The hair is dark, and cut short.", "The hair is long, and tied back.", "The hair is curly, and does as it likes.", "The hair is going grey at the sides."},
	"face":     {"The face is long and narrow.", "The cheeks are round, with a dimple in one.", "The eyebrows are thick and nearly meet.", "The ears stick out a little."},
	"eyes":     {"The eyes are dark and deep-set.", "The eyes are green.", "The eyes are pale, with lines at the corners.", "The eyes are brown and steady."},
	"mark":     {"There’s a small scar on the chin.", "There’s a mole high on one cheek.", "There are freckles across the nose.", "There’s a gap between the front teeth."},
	"carriage": {"Walks with long, easy strides.", "Never quite stands still.", "Leans in to listen.", "Holds both hands behind the back."},
}
