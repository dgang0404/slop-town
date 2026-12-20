// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Choosing your words carefully (owner, 20 December 2026: "flip through the
// {} slots so you can kind of edit your message"; by the question tool, the
// words picked change how the line lands, and townsfolk pick theirs the same
// way, by their nature). A way of asking (tone.go) has words in slots; each
// word can have a feel, from the lists feel-warm, feel-plain, feel-playful
// and feel-sharp, and how each feel suits the listener's nature is a small
// modifier to how the delivery is taken. A save without the lists has no
// feels, and nothing changes in it.

var feelNames = []string{"warm", "plain", "playful", "sharp"}

func feelIDs() []string {
	ids := make([]string, len(feelNames))
	for i, name := range feelNames {
		ids[i] = "feel-" + name
	}
	return ids
}

// maxWordFit is the most the words of one line count, for it or against it
// (docs/plans/fixed-numbers.md).
const maxWordFit = 2

// feelOf is a word's feel, or "".
func (b *Town) feelOf(word string) string {
	for _, name := range feelNames {
		for w := range strings.SplitSeq(b.Phrases["feel-"+name], "|") {
			if w = strings.TrimSpace(w); w != "" && strings.EqualFold(w, word) {
				return name
			}
		}
	}
	return ""
}

// wordFit is how the words suit the listener's nature: a warm word with
// someone warm, a plain one with someone careful, a playful one with someone
// outgoing help; a playful word with someone nervous or grieving, and a sharp
// one with anyone but the prickly, hurt.
func (b *Town) wordFit(listener string, words []string) int {
	e := b.Entities[listener]
	fit := 0
	for _, w := range words {
		switch b.feelOf(w) {
		case "warm":
			if e.Warm >= outgoingLevel {
				fit++
			}
		case "plain":
			if e.Careful >= outgoingLevel {
				fit++
			}
		case "playful":
			if e.Nerves >= outgoingLevel || b.mourns(listener) != "" {
				fit--
			} else if e.Outgoing >= outgoingLevel {
				fit++
			}
		case "sharp":
			if e.Warm > introvertedLevel {
				fit--
			}
		}
	}
	return min(maxWordFit, max(-maxWordFit, fit))
}

// toneLineID is the wording of a way of asking the speaker uses today: the
// same pick toneChoice makes.
func (b *Town) toneLineID(speaker, listener string, line SpeechLine, tone string) (string, wordMoment) {
	m := wordMoment{person: speaker, tick: b.now, key: fmt.Sprintf("tone/%s/%s/%s/%d", tone, speaker, listener, townDay(b.now))}
	ids := b.worded(toneLines(tone, toneTopic(line)))
	if len(ids) == 0 {
		return "", m
	}
	return ids[seededSample(b.Seed, "fragment/"+m.key, 0)%uint64(len(ids))], m
}

// lineSlot is a slot in a line, with the article before it, if any, and
// the words it can hold for this speaker now.
type lineSlot struct {
	article string
	words   []string
}

// lineSlots are a line's slots in order, or nil if it has none, or a kind
// of slot this can't flip.
func (b *Town) lineSlots(template string, m wordMoment) []lineSlot {
	if strings.Contains(template, "{~") || strings.Contains(template, "{workplace}") {
		return nil
	}
	var slots []lineSlot
	for _, match := range articleSlot.FindAllString(template, -1) {
		at := strings.IndexByte(match, '{')
		article, slot := match[:at], match[at:]
		var words []string
		for _, w := range b.Words[slot] {
			if b.fitsWord(w, m) && !slices.Contains(words, w.Word) {
				words = append(words, w.Word)
			}
		}
		if len(words) == 0 {
			return nil
		}
		slots = append(slots, lineSlot{article, words})
	}
	return slots
}

// sayWith is the line with the words at those places in its slots' lists.
func sayWith(template string, slots []lineSlot, at []int) string {
	n := 0
	return articleSlot.ReplaceAllStringFunc(template, func(match string) string {
		if n >= len(slots) {
			return match
		}
		words := slots[n].words
		w := words[(at[n]%len(words)+len(words))%len(words)]
		article := slots[n].article
		n++
		return agree(article, w) + w
	})
}

// wordsIn are the places of said's words in a line's slots' lists, if said
// is a form of the line. Capitals don't matter.
func wordsIn(template string, slots []lineSlot, said string) ([]int, bool) {
	var re strings.Builder
	re.WriteString("(?i)^")
	n, last := 0, 0
	for _, loc := range articleSlot.FindAllStringIndex(template, -1) {
		if n >= len(slots) {
			return nil, false
		}
		re.WriteString(regexp.QuoteMeta(template[last:loc[0]]))
		if slots[n].article != "" {
			re.WriteString("an? ")
		}
		words := slices.Clone(slots[n].words)
		slices.SortStableFunc(words, func(a, b string) int { return len(b) - len(a) }) // The longest first.
		for i, w := range words {
			words[i] = regexp.QuoteMeta(w)
		}
		re.WriteString("(" + strings.Join(words, "|") + ")")
		last, n = loc[1], n+1
	}
	re.WriteString(regexp.QuoteMeta(template[last:]) + "$")
	m := regexp.MustCompile(re.String()).FindStringSubmatch(strings.TrimSpace(said))
	if m == nil {
		return nil, false
	}
	at := make([]int, len(slots))
	for i, s := range slots {
		at[i] = slices.IndexFunc(s.words, func(w string) bool { return strings.EqualFold(w, m[i+1]) })
	}
	return at, true
}

// CarefulLine is a way of asking as it stands, with the words in it that can
// be flipped. Line.Words is what would be said.
type CarefulLine struct {
	Line  SpeechLine
	Slots []CarefulSlot
}

// CarefulSlot is one word that can be flipped, and the line with the word
// before it and after it in its list.
type CarefulSlot struct {
	Word     string
	Back, On SpeechLine
	Of       int // How many words it can be.
}

// Careful is a way of asking (a line with a Tone) as the speaker would say it
// to the listener, with line.Words, or the day's own words when that's empty;
// false if it has no words to flip, or line.Words isn't a form of it.
func (b *Town) Careful(speaker, listener string, line SpeechLine) (CarefulLine, bool) {
	base := line
	base.Words = ""
	if !slices.Contains(deliveries, line.Tone) || toneTopic(withoutTone(base)) == "" {
		return CarefulLine{}, false
	}
	id, m := b.toneLineID(speaker, listener, withoutTone(base), line.Tone)
	template := b.Phrases[id]
	slots := b.lineSlots(template, m)
	if len(slots) == 0 {
		return CarefulLine{}, false
	}
	said := line.Words
	if said == "" {
		said = b.toneChoice(speaker, listener, withoutTone(base), line.Tone).Words
	}
	at, ok := wordsIn(template, slots, said)
	if !ok {
		return CarefulLine{}, false
	}
	shaped := func(at []int) SpeechLine {
		l := base
		l.Words = sayWith(template, slots, at)
		return l
	}
	c := CarefulLine{Line: shaped(at)}
	for i, s := range slots {
		turned := func(by int) SpeechLine {
			next := slices.Clone(at)
			next[i] += by
			return shaped(next)
		}
		c.Slots = append(c.Slots, CarefulSlot{Word: s.words[at[i]], Back: turned(-1), On: turned(1), Of: len(s.words)})
	}
	return c, true
}

// withoutTone is the plain question a way of asking puts.
func withoutTone(line SpeechLine) SpeechLine {
	for _, base := range []SpeechLine{checkInQuestion, NewsLine, HelpLine, MindLine, WorkLine} {
		if base.Topic == line.Topic && base.Intent == line.Intent {
			return base
		}
	}
	return SpeechLine{}
}

// chosenWords are the words in a way of asking's slots as said, if it's a
// form of the speaker's line for today.
func (b *Town) chosenWords(speaker, listener string, line SpeechLine, said string) []string {
	id, m := b.toneLineID(speaker, listener, withoutTone(line), line.Tone)
	template := b.Phrases[id]
	slots := b.lineSlots(template, m)
	at, ok := wordsIn(template, slots, said)
	if !ok {
		return nil
	}
	words := make([]string, len(at))
	for i, n := range at {
		words[i] = slots[i].words[n]
	}
	return words
}

// carefulWords are the words a careful speaker picks for this listener: for
// each slot, the word that suits them best as the speaker knows them. A
// stranger gets the day's own words.
func (b *Town) carefulWords(speaker, listener string, c DialogueChoice) string {
	if b.Entities[speaker].Careful < outgoingLevel || !b.knowsForTalk(speaker, listener) {
		return c.Words
	}
	shaped, ok := b.Careful(speaker, listener, SpeechLine{Topic: c.Line.Topic, Intent: c.Line.Intent, Tone: c.Line.Tone, Source: c.Line.Source, To: c.Line.To, Words: c.Words})
	if !ok {
		return c.Words
	}
	line := shaped.Line
	for i := range shaped.Slots {
		best, bestFit := line, b.wordFit(listener, b.chosenWords(speaker, listener, line, line.Words))
		try := line
		for range shaped.Slots[i].Of {
			next, ok := b.Careful(speaker, listener, try)
			if !ok {
				break
			}
			try = next.Slots[i].On
			if fit := b.wordFit(listener, b.chosenWords(speaker, listener, try, try.Words)); fit > bestFit {
				best, bestFit = try, fit
			}
		}
		line = best
	}
	return line.Words
}
