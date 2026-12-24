// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
	"strings"
)

// Emojis, for how a line lands (owner, 21 December 2026; docs/plans/
// richer-words.md, "Slang and emojis"). Never part of the words and never
// hard-coded: each comes from a lexicon list by feeling, so packs can add
// their own, and the terminal's switch can leave them out. A line that moves
// the listener carries one: a joke that pleases gets a laugh, other pleasure a
// smile, a line that irritates a cross face, one that embarrasses a blush, and
// one that lowers their spirits a sigh. A line that moves nobody has none.
// Someone feeling low who's pleased all the same gives a wan smile, never a
// beam or a laugh (owner, 24 December 2026, from the talk printouts). A tease
// that lands gets a cheeky face, and pleasure from someone the listener is
// fond of a fond one. Every emoji is one a terminal font from 2016 on shows:
// none newer, and none that needs a hidden modifier (owner, 24 December 2026:
// "some are just squares"). A warning shrugged off gets a shrug.
//
// Each feeling has text faces too, in a face_ list beside its emoji_ one
// (owner, 24 December 2026): the town picks both, and a screen set to faces
// shows the face, ¯\_(ツ)_/¯ and the like, in the emoji's place. A face may
// hold a bar or a brace, released with a backslash (word_slots.go).

var emojiIDs = []string{"words-emoji_laugh", "words-emoji_smile", "words-emoji_wan", "words-emoji_cross", "words-emoji_blush", "words-emoji_sigh", "words-emoji_tease", "words-emoji_fond", "words-emoji_shrug",
	"words-face_laugh", "words-face_smile", "words-face_wan", "words-face_cross", "words-face_blush", "words-face_sigh", "words-face_tease", "words-face_fond", "words-face_shrug"}

// emojiList is the list for how the listener took it, or "".
func (b *Town) emojiList(x Exchange, speaker string, was face, now SpatialEntity) string {
	switch {
	case now.Pleased > was.pleased:
		low := now
		low.Mood = min(now.Mood, was.mood) // Low when it was said, though it lifts them a little.
		if b.feelsLow(low) {
			return "emoji_wan" // Glad of it, on a low day (mood_threshold.go).
		}
		if x.Statement.Intent == teaseIntent || x.Statement.Intent == "joke" && x.Statement.Topic == "tease" {
			return "emoji_tease" // Taken in good part.
		}
		if isJoke(x.Statement) || x.Delivery == "laugh" {
			return "emoji_laugh"
		}
		if now.Affection[speaker] >= fondLevel {
			return "emoji_fond"
		}
		return "emoji_smile"
	case now.Irritated > was.irritated:
		return "emoji_cross"
	case now.Embarrassed > was.embarrassed:
		return "emoji_blush"
	case now.Mood < was.mood:
		return "emoji_sigh"
	case x.Delivery == "shrugged":
		return "emoji_shrug" // Not moved at all, and showing it.
	}
	return ""
}

// markEmojis gives each exchange this turn the emoji for how it landed.
func (b *Town) markEmojis(before map[string]face, events []Event) []Event {
	if before == nil {
		return events
	}
	events = slices.Clone(events)
	for i, ev := range events {
		x := ev.Payload.Dialogue
		listener := ev.Payload.Target
		was, ok := before[listener]
		if ev.Kind != "actors_conversed" || !ok || x.Emoji != "" {
			continue
		}
		list := b.emojiList(x, ev.ActorID, was, b.Entities[listener])
		if list == "" || !b.hasWordList(list) {
			continue
		}
		key := "emoji/" + listener + "/" + strconv.FormatUint(ev.Sequence, 10)
		events[i].Payload.Dialogue.Emoji = b.fillSlots("{~"+list+"}", key)
		if faces := "face_" + strings.TrimPrefix(list, "emoji_"); b.hasWordList(faces) {
			events[i].Payload.Dialogue.Face = b.fillSlots("{~"+faces+"}", key)
		}
	}
	return events
}

// withEmoji puts the emoji beside the quoted reply in a message.
func withEmoji(message string, x Exchange) string {
	if x.Emoji == "" || x.Reply == "" {
		return message
	}
	quoted := "“" + x.Reply + "”"
	return strings.Replace(message, quoted, quoted+" "+x.Emoji, 1)
}
