// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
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

const longestPackLine = 240

// validPackLines checks a pack's own lines before any town uses them.
func validPackLines(lines map[string]string) error {
	for _, id := range slices.Sorted(maps.Keys(lines)) {
		line := lines[id]
		if len(id) > 64 || !voiceID.MatchString(id) || strings.Contains(id, "~") {
			return fmt.Errorf("lines: invalid line id %q", id)
		}
		if line == "" || !utf8.ValidString(line) || utf8.RuneCountInString(line) > longestPackLine || strings.TrimSpace(line) != line {
			return fmt.Errorf("lines: line %q is empty, too long, not text, or starts or ends with space", id)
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
