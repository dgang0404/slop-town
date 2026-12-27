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
//
// Each person keeps a few of each list as their own, drawn from the seed, so
// one laughs 😂 and another 😆, and townsfolk emote differently in emojis as
// well as words (owner, 24 December 2026). A line that tells the listener
// something new, a secret, a rumour or a warning taken to heart, surprises
// them, and comfort that lands gets a hug.
//
// A grown-up pack can bring an emoji_close list of its own, with a face_close
// beside it, for its warm close-company lines: asking, saying yes, staying
// (owner, 24 December 2026: 😈 on "some of the adult lines but not over
// used"). The base game has no such list, so its lines go by the others. A
// check, a stop, a safeword or a no never gets one.

var emojiIDs = []string{"words-emoji_laugh", "words-emoji_smile", "words-emoji_wan", "words-emoji_cross", "words-emoji_blush", "words-emoji_sigh", "words-emoji_tease", "words-emoji_fond", "words-emoji_shrug", "words-emoji_surprise", "words-emoji_hug",
	"words-face_laugh", "words-face_smile", "words-face_wan", "words-face_cross", "words-face_blush", "words-face_sigh", "words-face_tease", "words-face_fond", "words-face_shrug", "words-face_surprise", "words-face_hug"}

// emojiHabit is how many of a list's emojis someone keeps as their own.
var emojiHabit = seededNumber{"emoji habit", 2, 4}

// ownEmoji is one of the few emojis of a list this person uses, for a line.
func (b *Town) ownEmoji(person, list, key string) string {
	words := b.wordList(list)
	own := slices.Clone(words)
	if n := b.numberOf(person, emojiHabit); n < len(words) {
		own = own[:0]
		for i := 0; len(own) < n; i++ { // Distinct, drawn by the seed.
			w := words[seededSample(b.Seed, "emoji-habit/"+person+"/"+list, uint64(i))%uint64(len(words))]
			if !slices.Contains(own, w) {
				own = append(own, w)
			}
		}
	}
	return own[seededSample(b.Seed, key, 0)%uint64(len(own))]
}

// toldNews is a line that tells the listener something they didn't know.
func toldNews(x Exchange) bool {
	switch x.Statement.Intent {
	case confideIntent, rumorIntent, SecretIntent, TellSecretIntent, letSlipIntent:
		return true
	case WarnIntent:
		return x.Delivery != "shrugged"
	}
	return false
}

// emojiList is the list for how the listener took it, or "".
func (b *Town) emojiList(x Exchange, speaker string, was face, now SpatialEntity) string {
	if quietClose(x) {
		return "" // A check, a stop, a safeword or a no never gets a face (owner, 24 December 2026).
	}
	if toldNews(x) && now.Irritated <= was.irritated && now.Mood >= was.mood {
		return "emoji_surprise"
	}
	if warmClose(x) && b.hasWordList("emoji_close") {
		return "emoji_close" // A pack's own, for its warm moments.
	}
	if x.Consoled || x.Statement.Intent == condoleIntent && (now.Pleased > was.pleased || now.Mood > was.mood) {
		return "emoji_hug" // Comfort that lands, on a low day above all.
	}
	switch {
	case now.Pleased > was.pleased:
		low := now
		low.Mood = min(now.Mood, was.mood) // Low when it was said, though it lifts them a little.
		if b.feelsLow(low) || x.Condition == needsSeat || x.Condition == shaken {
			return "emoji_wan" // Glad of it, on a low day (mood_threshold.go), or glad to be asked when they've said they're not good.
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
		events[i].Payload.Dialogue.Emoji = b.ownEmoji(listener, list, key)
		if faces := "face_" + strings.TrimPrefix(list, "emoji_"); b.hasWordList(faces) {
			events[i].Payload.Dialogue.Face = b.ownEmoji(listener, faces, key)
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

// warmClose is a close-company line that lands warmly, a yes or a staying,
// never one that checks, slows, stops, waits or says no. These lines move
// bonds, not the moment's pleasure, so they're read by what was said.
// quietClose is a close-company line that is a check, a stop, a safeword
// or a no, or answered with one.
func quietClose(x Exchange) bool {
	line := x.Statement
	if line.Intent != closeIntent {
		return false
	}
	return line.Tone == "no" || x.Delivery == "stop" || x.Delivery == "no" || slices.Contains([]string{"check", "stop", "safeword", safeEase, safeAskAll, safeAskOwn}, line.Topic)
}

func warmClose(x Exchange) bool {
	line := x.Statement
	if line.Intent != closeIntent || line.Tone == "no" {
		return false
	}
	switch line.Topic {
	case "ask", "play-ask":
		return x.Delivery == "yes"
	case "answer":
		return line.Tone == "yes"
	case "stay", "full", "play-yes":
		return x.Delivery != "stop" && x.Delivery != "no"
	}
	return false
}
