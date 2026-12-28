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
	return []string{"height", "build", "hair", "face", "eyes", "skin", "voice", "hands", "limbs", "mark", "mark2", "tattoo", "piercing", "bodymod", "carriage"}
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

// Several lines on one part (owner, 20 December 2026): the face, skin,
// voice, hands, arms and legs, what people notice and how someone carries
// themselves can each have up to lookMost lines, never two about the same
// thing (look-features-PART). Everyone gets one to lookMost by the seed, and
// the player picks theirs. A town saved before the features has one line a
// part, and a second thing people notice.
const lookMost = 3

var manyLooks = []string{"face", "skin", "voice", "hands", "limbs", "mark", "tattoo", "piercing", "bodymod", "carriage"}

const lookFeaturePrefix = "look-features-"

func lookFeatureIDs() []string {
	var ids []string
	for _, part := range manyLooks {
		ids = append(ids, lookFeaturePrefix+part)
	}
	return ids
}

// LookMany reports whether a part can take several lines.
func LookMany(part string) bool { return slices.Contains(manyLooks, part) }

// lookFeatures are what each of a part's flip patterns is about, in order.
func (b *Town) lookFeatures(part string) []string {
	body := b.Phrases[lookFeaturePrefix+part]
	if body == "" {
		return nil
	}
	return strings.Split(body, "|")
}

// manyLooksOn reports whether this town's words give a part several lines.
func (b *Town) manyLooksOn(part string) bool {
	return LookMany(part) && len(b.lookFeatures(part)) > 0
}

// lookFeature is what a line of a part is about: its pattern's feature, or
// the line itself where the words don't say.
func (b *Town) lookFeature(part, line string) string {
	flip := b.lookFlip(part, line)
	if at := slices.Index(b.lookFlips(part), flip); flip != "" && at >= 0 {
		if features := b.lookFeatures(part); at < len(features) {
			return features[at]
		}
	}
	return strings.ToLower(strings.TrimSpace(line))
}

// LookLines are a part's lines as kept: several are one to a line.
func LookLines(said string) []string {
	var out []string
	for line := range strings.SplitSeq(said, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// Of a child only these are told.
var childLook = []string{"hair", "eyes"}

// lookPart is one part of how someone looks, in a sentence.
func (b *Town) lookPart(id, part string) string {
	if part == "mark2" && b.manyLooksOn("mark") {
		return "" // What people notice takes several lines instead.
	}
	if e := b.Entities[id]; part == "mark" && e.Kind == Actor && (e.GlassesOff || !e.Glasses) && b.looksGlasses(id) {
		return strings.Join(b.marksBare(id), " ") // glasses.go
	}
	if b.selfOf(id) == b.playerID() {
		if asked := b.asked().Look[part]; asked != "" {
			return strings.Join(b.artTold(part, LookLines(asked)), " ")
		}
	}
	if b.manyLooksOn(part) && !b.isChild(id) {
		return strings.Join(b.someLooks(id, part), " ")
	}
	return b.oneLook(id, part, b.selfOf(id))
}

// lookShares is a part whose lines can't say what an earlier part's already
// said: a limp and long, easy strides are both how someone walks.
var lookShares = map[string]string{"carriage": "limbs"}

// someLooks are one to lookMost seeded lines of a part, each about a
// different thing, the same for life.
func (b *Town) someLooks(id, part string) []string {
	if bodyArtMost[part] > 0 {
		return b.bodyArt(id, part)
	}
	self := b.selfOf(id) // carry_on.go
	n := 1 + int(seededSample(b.Seed, "look/many/"+part+"/"+self, 0)%lookMost)
	var lines, about, said []string
	if earlier := lookShares[part]; earlier != "" {
		for _, line := range b.someLooks(id, earlier) {
			said = append(said, b.lookFeature(earlier, line))
		}
	}
	for try := 0; len(lines) < n && try < n*markTries; try++ {
		key := self
		if try > 0 {
			key = fmt.Sprintf("%s/many/%d", self, try)
		}
		line := b.oneLook(id, part, key)
		if line == "" {
			break
		}
		if feature := b.lookFeature(part, line); !slices.Contains(about, feature) && !slices.Contains(said, feature) {
			lines, about = append(lines, line), append(about, feature)
		}
	}
	return lines
}

// oneLook is a seeded line of a part, drawn by key.
func (b *Town) oneLook(id, part, key string) string {
	self, seedKey := b.selfOf(id), "look/"+part+"/"+key
	catalog := "closer-" + lookOf(part)
	if b.isChild(id) {
		catalog += "-child"
	}
	m := wordMoment{person: id, key: key, tick: b.now, stable: true}
	said := b.lineAt(catalog, "", nil, m)
	if part == "mark2" && said != "" { // Another of the first's lines, never the same one.
		first := said
		for try := 2; try < markTries && said == first; try++ {
			m.key = fmt.Sprintf("%s/%d", self, try)
			said = b.lineAt(catalog, "", nil, m)
		}
		if said == first {
			return ""
		}
	}
	if said == "" {
		if len(plainLooks[part]) == 0 { // A part this town has no words for.
			return ""
		}
		return plainLooks[part][seededSample(b.Seed, "look/"+part+"/"+self, 0)%uint64(len(plainLooks[part]))]
	}
	// The seed flips the line's words as a player could, the same for life.
	if flip := b.lookFlip(part, said); flip != "" {
		var picks map[string][]string
		if tracing() {
			picks = map[string][]string{}
		}
		said = b.fillSlotsRecording(flip, seedKey, picks)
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
	for _, id := range append(lookFlipIDs(), lookFeatureIDs()...) {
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

// Many reports whether a part takes several lines, up to LookMost.
func (k LookBook) Many(part string) bool { return k.b.manyLooksOn(part) }

// Offered reports whether the new game offers a part: a second thing people
// notice only where what people notice takes one line.
func (k LookBook) Offered(part string) bool {
	return len(k.Lines[part]) > 0 && (part != "mark2" || !k.Many("mark"))
}

// Feature is what a line of a part is about; two lines about the same thing
// never stand together.
func (k LookBook) Feature(part, said string) string {
	if i := k.Line(part, said); i >= 0 {
		return k.b.lookFeature(part, k.Lines[part][i])
	}
	return strings.ToLower(said)
}

// Some is one line of a part, or for a part that takes several, one to
// LookMost of them about different things, one to a line.
func (k LookBook) Some(part string, draw func(int) int) string {
	if !k.Many(part) {
		return k.Any(part, draw)
	}
	n := 1 + draw(lookMost)
	none := bodyArtNone[part]
	if none != "" && draw(2) == 0 {
		return none
	}
	var lines, about []string
	for try := 0; len(lines) < n && try < n*markTries; try++ {
		line := k.Any(part, draw)
		if feature := k.Feature(part, line); line != "" && line != none && !slices.Contains(about, feature) {
			lines, about = append(lines, line), append(about, feature)
		}
	}
	return strings.Join(lines, "\n")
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

// LookMost is how many lines a part that takes several can have.
func LookMost(part string) int {
	if most := bodyArtMost[part]; most > 0 {
		return most
	}
	return lookMost
}

func validLook(look map[string]string) bool {
	for part, said := range look {
		lines := LookLines(said)
		if !slices.Contains(LookParts(), part) || len(lines) == 0 || len(lines) > 1 && !LookMany(part) || len(lines) > LookMost(part) {
			return false
		}
		for _, line := range lines {
			if strings.ContainsAny(line, "{}") || !plainText(line, 160) {
				return false
			}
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
