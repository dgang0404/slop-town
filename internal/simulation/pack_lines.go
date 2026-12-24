// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A pack can bring lines of its own (docs/content-packs.md). They are checked
// like a pack's voice: a plain id, one line of printable text, at most 240
// characters. An id the catalog already tells is an error: that line is
// reworded with voice, not replaced here. The lines are saved with the town,
// so a save reads the same without the pack files.
//
// A line whose id is words- and a list's name (words-emoji_close) is a word
// list of the pack's own, its words parted by bars, for a list the base game
// doesn't have (owner, 24 December 2026). Each word is checked as a line is,
// and a list holds at most maxListEntries.

const longestPackLine = 240

// packListID names a pack's own word list (word_slots.go's wordListPrefix).
var packListID = regexp.MustCompile(`^words-[a-z][a-z0-9_]*$`)

// validPackLines checks a pack's own lines before any town uses them.
func validPackLines(lines map[string]string) error {
	for _, id := range slices.Sorted(maps.Keys(lines)) {
		line := lines[id]
		if len(id) > 64 || !voiceID.MatchString(id) && !packListID.MatchString(id) || strings.Contains(id, "~") {
			return fmt.Errorf("lines: invalid line id %q", id)
		}
		parts := []string{line} // A word list is checked word by word, each as long as a line may be.
		if packListID.MatchString(id) {
			if parts = splitWords(line); len(parts) > maxListEntries {
				return fmt.Errorf("lines: list %q has more than %d words", id, maxListEntries)
			}
			if len(parts) != unreleasedBars(line)+1 {
				return fmt.Errorf("lines: list %q has an empty word", id)
			}
		}
		for _, part := range parts {
			if part == "" || !utf8.ValidString(part) || utf8.RuneCountInString(part) > longestPackLine || strings.TrimSpace(part) != part {
				return fmt.Errorf("lines: line %q is empty, too long, not text, or starts or ends with space", id)
			}
		}
		for _, r := range line {
			if r != '\n' && !unicode.IsPrint(r) {
				return fmt.Errorf("lines: line %q has a character that can't be shown", id)
			}
		}
	}
	return nil
}

// applyPackLines adds the packs' own lines to the town's catalog.
func (b *Town) applyPackLines() error {
	if b.Content == nil || len(b.Content.Lines) == 0 {
		return nil
	}
	if b.Phrases == nil {
		return nil // Without the catalog there is nowhere to put them.
	}
	for _, id := range slices.Sorted(maps.Keys(b.Content.Lines)) {
		if _, taken := b.Phrases[id]; taken {
			return fmt.Errorf("pack lines: %q is already a line this game tells", id)
		}
		b.Phrases[id] = b.Content.Lines[id]
	}
	return nil
}

// packLine is a line a pack brought, or the fallback when the town has none.
func (b *Town) packLine(id, fallback string) string {
	if b.Content != nil {
		if line := b.Content.Lines[id]; line != "" {
			return b.phrase(id, line)
		}
	}
	return b.phrase(id, fallback)
}

// unreleasedBars counts the bars that part a list's words, not those a
// backslash released (word_slots.go).
func unreleasedBars(body string) int {
	n, release := 0, false
	for _, r := range body {
		switch {
		case release:
			release = false
		case r == releaseChar:
			release = true
		case r == '|':
			n++
		}
	}
	return n
}
