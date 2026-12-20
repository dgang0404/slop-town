// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Braces round the slotted words, {like this}, while playing (owner, 20
// December 2026): a developer's setting, off unless it's turned on, that shows
// which words the seed or the moment filled in and which belong to the line.
// The marked copy (marked.go) says more, in a file of its own. The braces go on
// as the text is written, so nothing the game keeps or works from has any.

// mostSlotLines is how many filled lines are remembered: a long wait in a big
// town fills far more than anyone reads.
var mostSlotLines = 20000

type slotBraces struct {
	mu       sync.Mutex
	on       bool
	now, was []simulation.TraceLine // Filled since the last command, and before it.
	seen     map[simulation.TraceLine]bool
}

// set turns the braces on or off, and the simulation's trace with them, so
// that play pays nothing for it when they're off.
func (s *slotBraces) set(on bool) {
	s.mu.Lock()
	s.on, s.now, s.was, s.seen = on, nil, nil, map[simulation.TraceLine]bool{}
	s.mu.Unlock()
	if on {
		simulation.SetTrace(s.record)
	} else {
		simulation.SetTrace(nil)
	}
}

func (s *slotBraces) showing() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.on
}

func (s *slotBraces) record(line simulation.TraceLine) {
	if line.Values == "" {
		return // Nothing in it was filled.
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.on && !s.seen[line] && len(s.now) < mostSlotLines {
		s.seen[line] = true
		s.now = append(s.now, line)
	}
}

// next is a new command: lines from before the last one are let go.
func (s *slotBraces) next() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.now) > 0 {
		s.was, s.now = s.now, nil
		clear(s.seen)
	}
}

// mark is the text with braces round its slotted words.
func (s *slotBraces) mark(text string) string {
	if !s.showing() {
		return text
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return braceSlots(text, s.now, s.was)
}

// slotWriter puts the braces in as the game's text is written.
type slotWriter struct {
	io.Writer
	braces *slotBraces
}

func withSlots(out io.Writer, braces *slotBraces) io.Writer {
	if braces == nil {
		return out
	}
	return slotWriter{out, braces}
}

func (w slotWriter) Write(b []byte) (int, error) {
	if !w.braces.showing() || drawing.Match(b) {
		return w.Writer.Write(b)
	}
	lines := strings.Split(w.braces.mark(string(b)), "\n")
	for i, plain := range strings.Split(string(b), "\n") {
		if i < len(lines) && strings.HasPrefix(plain, "> ") {
			lines[i] = plain // What was typed is the player's own.
		}
	}
	if _, err := io.WriteString(w.Writer, strings.Join(lines, "\n")); err != nil {
		return 0, err
	}
	return len(b), nil
}

type span struct{ start, end int }

// filledPiece is a filled line, or a sentence of one, and where its slots are.
type filledPiece struct {
	text  string
	slots []span
	own   int // Letters that belong to the line, not to a slot.
}

var sentenceEnd = regexp.MustCompile(`[.!?:]”?\s+|\n`)

// filledLine rebuilds a line as it was told, and its sentences on their own,
// since a long description is shortened before it's shown.
func filledLine(line simulation.TraceLine) []filledPiece {
	parts := slotPattern.Split(strings.TrimSpace(line.Text), -1)
	values := strings.Split(line.Values, "\x00")
	if len(parts) != len(values)+1 {
		return nil
	}
	whole := filledPiece{}
	var pieces []filledPiece
	piece := filledPiece{}
	add := func(text string, slot bool) {
		for _, p := range []*filledPiece{&whole, &piece} {
			if slot {
				p.slots = append(p.slots, span{len(p.text), len(p.text) + len(text)})
			} else {
				p.own += letters(text)
			}
			p.text += text
		}
	}
	cut := func() {
		if len(piece.slots) > 0 && piece.own >= 4 {
			pieces = append(pieces, piece)
		}
		piece = filledPiece{}
	}
	for i, part := range parts {
		if i < len(values) && (strings.HasSuffix(part, "the ") || strings.HasSuffix(part, "The ")) {
			if r, _ := utf8.DecodeRuneInString(values[i]); unicode.IsUpper(r) && strings.Contains(values[i], " ") {
				part = part[:len(part)-4] // Someone's own name takes no “the”.
			}
		}
		at := 0
		for _, end := range sentenceEnd.FindAllStringIndex(part, -1) {
			add(part[at:end[0]+1], false)
			cut()
			whole.text += part[end[0]+1 : end[1]]
			at = end[1]
		}
		add(part[at:], false)
		if i < len(values) {
			add(values[i], true)
		}
	}
	split := len(pieces) > 0
	cut()
	if !split {
		pieces = nil
	}
	return append([]filledPiece{whole}, pieces...)
}

func letters(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}

// braceSlots finds each filled line in the text and puts braces round its
// slots. A slot filled from a line with slots of its own keeps both pairs.
func braceSlots(text string, lines ...[]simulation.TraceLine) string {
	type found struct {
		span
		own int
	}
	var all []found
	for _, some := range lines {
		for _, line := range some {
			for _, p := range filledLine(line) {
				places := findPiece(text, p)
				for _, at := range places {
					for _, s := range p.slots {
						all = append(all, found{span{at + s.start, at + s.end}, p.own})
					}
				}
				if len(places) > 0 {
					break // The whole line, so not its sentences again.
				}
			}
		}
	}
	// The surest first: a line with more words of its own wins where two disagree.
	slices.SortStableFunc(all, func(a, b found) int { return cmp.Compare(b.own, a.own) })
	var kept []span
	for _, f := range all {
		if !slices.ContainsFunc(kept, func(k span) bool { return f.span == k || crosses(f.span, k) }) {
			kept = append(kept, f.span)
		}
	}
	// Closing braces before opening ones; the inner pair closes first and opens last.
	type brace struct {
		at, size int
		open     bool
	}
	var braces []brace
	for _, k := range kept {
		braces = append(braces, brace{k.start, k.end - k.start, true}, brace{k.end, k.end - k.start, false})
	}
	slices.SortStableFunc(braces, func(a, b brace) int {
		switch {
		case a.at != b.at:
			return a.at - b.at
		case a.open != b.open:
			if a.open {
				return 1
			}
			return -1
		case a.open:
			return b.size - a.size
		}
		return a.size - b.size
	})
	var out strings.Builder
	at := 0
	for _, b := range braces {
		out.WriteString(text[at:b.at])
		if b.open {
			out.WriteByte('{')
		} else {
			out.WriteByte('}')
		}
		at = b.at
	}
	return out.String() + text[at:]
}

func crosses(a, b span) bool {
	return a.start < b.end && b.start < a.end && !(a.start >= b.start && a.end <= b.end) && !(b.start >= a.start && b.end <= a.end)
}

// findPiece is each place a filled piece shows in the text, as whole words,
// with its first letter as it was told or made a capital.
func findPiece(text string, p filledPiece) []int {
	if letters(p.text) < 3 {
		return nil // “A” or “5” on its own could be anything.
	}
	forms := []string{p.text}
	if r, size := utf8.DecodeRuneInString(p.text); unicode.IsLower(r) && len(string(unicode.ToUpper(r))) == size {
		forms = append(forms, string(unicode.ToUpper(r))+p.text[size:])
	}
	var places []int
	for _, form := range forms {
		for from := 0; ; {
			i := strings.Index(text[from:], form)
			if i < 0 {
				break
			}
			at := from + i
			before, _ := utf8.DecodeLastRuneInString(text[:at])
			after, _ := utf8.DecodeRuneInString(text[at+len(form):])
			first, _ := utf8.DecodeRuneInString(form)
			last, _ := utf8.DecodeLastRuneInString(form)
			if !(wordRune(first) && wordRune(before)) && !(wordRune(last) && wordRune(after)) {
				places = append(places, at)
			}
			from = at + len(form)
		}
	}
	return places
}

func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// slotsWanted is the developer's saved choice: off, unless turned on.
func slotsWanted() bool {
	var saved struct{ Slots string }
	if path, err := settingsPath(); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			json.Unmarshal(data, &saved)
		}
	}
	return saved.Slots == "on"
}

// setSlots answers "slots", "slots on" and "slots off".
func (s townSession) setSlots(line string) string {
	if s.braces == nil {
		return "Slotted words can't be shown in a transcript. Its marked copy has them."
	}
	_, value, _ := strings.Cut(line, " ")
	if value != "" {
		s.braces.set(value == "on")
		if s.refreshMap != nil {
			s.refreshMap()
		}
		if err := saveSettings(map[string]any{"slots": value}); err != nil {
			return fmt.Sprintf("Slotted words are %s. It couldn't be saved for next time: %v.", value, err)
		}
	}
	if !s.braces.showing() {
		return "Slotted words look like any others. Type “slots on” to put {} round them."
	}
	return "Slotted words have {} round them, from here on. A word with none belongs to its line, or comes from the code. Type “slots off” to turn them off."
}
