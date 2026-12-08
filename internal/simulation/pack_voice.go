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

// Packs change how the game reads (owner note, 7 December 2026: “the
// simulation decides what happened, and the pack decides how it is told”).
// From packVoiceVersion, a pack's lists.json can carry a voice: catalog lines
// by id, with the words this pack tells them in. A later pack's line replaces
// an earlier one's. A line keeps the placeholders it fills ({name}, {reply})
// and may drop some, but may not add new ones. An empty line leaves out a
// voice or a gesture (an id with “~”), which then falls back to the plain
// words. The voice is saved with the town's content, and its lines with the
// town's phrases, so a save reads the same with or without the pack.
const packVoiceVersion = 222

var (
	voiceID          = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*(~[a-z]+)?$`)
	voicePlaceholder = regexp.MustCompile(`\{[^{}]*\}`)
)

const longestVoiceLine = 240

// validVoice checks a pack voice's ids and lines, before any town uses them.
func validVoice(voice map[string]string) error {
	for _, id := range slices.Sorted(maps.Keys(voice)) {
		line := voice[id]
		if len(id) > 64 || !voiceID.MatchString(id) {
			return fmt.Errorf("voice: invalid line id %q", id)
		}
		if line == "" {
			if !strings.Contains(id, "~") {
				return fmt.Errorf("voice: %q can't be left out, only a voice or gesture (an id with ~) can", id)
			}
			continue
		}
		if !utf8.ValidString(line) || utf8.RuneCountInString(line) > longestVoiceLine || strings.TrimSpace(line) != line {
			return fmt.Errorf("voice: line %q is too long, not text, or starts or ends with space", id)
		}
		for _, r := range line {
			if r != '\n' && !unicode.IsPrint(r) {
				return fmt.Errorf("voice: line %q has a character that can't be shown", id)
			}
		}
	}
	return nil
}

// applyPackVoice tells the town's catalog lines in its packs' voice.
func (b *Town) applyPackVoice() error {
	if b.ContentVersion < packVoiceVersion || b.Content == nil || len(b.Content.Voice) == 0 || b.Phrases == nil {
		return nil // Without the catalog there are no lines to tell another way.
	}
	for _, id := range slices.Sorted(maps.Keys(b.Content.Voice)) {
		base, ok := b.Phrases[id]
		if !ok {
			return fmt.Errorf("pack voice: %q isn't a line this game tells", id)
		}
		line := b.Content.Voice[id]
		for _, p := range voicePlaceholder.FindAllString(line, -1) {
			if !strings.Contains(base, p) {
				return fmt.Errorf("pack voice: %q uses %s, which that line doesn't fill", id, p)
			}
		}
		b.Phrases[id] = line
	}
	return nil
}
