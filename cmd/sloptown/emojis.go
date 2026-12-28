// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Emojis, for how a line lands (owner, 21 December 2026): the town fills
// them from the lexicon's lists, beside the words; this switch leaves them
// out. They're on unless turned off, kept with the player's settings, and set
// to faces unless pictures are asked for (owner, 28 December 2026): a text face
// for the same feeling stands in each one's place, such as ¯\_(ツ)_/¯. Or both
// show, the picture and then the face.
type emojiSetting struct{ on, faces, both bool }

func (e *emojiSetting) showing() bool { return e == nil || e.on }

func emojisWanted() *emojiSetting {
	var saved struct{ Emojis string }
	json.Unmarshal(settingsData(), &saved) // The save's own, over the last used (save_settings.go).
	return &emojiSetting{on: saved.Emojis != "off", faces: saved.Emojis != "on" && saved.Emojis != "off", both: saved.Emojis == "both"}
}

// shown is a turn's message as this setting shows it: the town's emoji, or
// the text face it picked with it, or the two together.
func (e *emojiSetting) shown(r simulation.Result) string {
	if e == nil || !e.on || !e.faces || r.Emoji == "" || r.Face == "" {
		return r.Message
	}
	face := r.Face
	if e.both {
		face = r.Emoji + " " + face
	}
	return strings.Replace(r.Message, " "+r.Emoji, " "+face, 1)
}

// withReleased gives back each brace a word released, as the last step
// before the screen (simulation.Released).
func withReleased(out io.Writer) io.Writer { return releasedWriter{out} }

type releasedWriter struct{ io.Writer }

func (w releasedWriter) Write(b []byte) (int, error) {
	if _, err := io.WriteString(w.Writer, simulation.Released(curled(string(b)))); err != nil {
		return 0, err
	}
	return len(b), nil
}

// emojiWriter leaves emojis out of the game's text while they're off.
type emojiWriter struct {
	io.Writer
	setting *emojiSetting
}

func withEmojis(out io.Writer, e *emojiSetting) io.Writer {
	if e == nil {
		return out
	}
	return emojiWriter{out, e}
}

func (w emojiWriter) Write(b []byte) (int, error) {
	if w.setting.showing() {
		return w.Writer.Write(b)
	}
	if _, err := io.WriteString(w.Writer, withoutEmojis(string(b))); err != nil {
		return 0, err
	}
	return len(b), nil
}

// isEmoji is a picture character, or one that joins or shapes one.
func isEmoji(r rune) bool {
	return r >= 0x1F000 && r <= 0x1FAFF || r >= 0x2600 && r <= 0x27BF || r == 0xFE0F || r == 0x200D
}

// withoutEmojis is the text with its emojis and the space before each taken out.
func withoutEmojis(text string) string {
	if !strings.ContainsFunc(text, isEmoji) {
		return text
	}
	var out strings.Builder
	for _, r := range text {
		if isEmoji(r) {
			s := out.String()
			if trimmed := strings.TrimRightFunc(s, func(r rune) bool { return r == ' ' }); len(trimmed) < len(s) && !unicode.IsSpace(lastRune(trimmed)) {
				out.Reset()
				out.WriteString(trimmed)
			}
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}

func lastRune(s string) rune {
	for i := len(s) - 1; i >= 0; i-- {
		if r := rune(s[i]); r < 0x80 {
			return r
		}
		return 'x'
	}
	return '\n'
}

// setEmojis answers "emojis", "emojis on", "emojis faces", "emojis
// both" and "emojis off".
func (s townSession) setEmojis(line string) string {
	if s.emojis == nil {
		return "Emojis follow your settings when you play."
	}
	_, value, _ := strings.Cut(line, " ")
	if value != "" {
		s.emojis.on, s.emojis.faces, s.emojis.both = value != "off", value == "faces" || value == "both", value == "both"
		if err := saveSettings(map[string]any{"emojis": value}); err != nil {
			return fmt.Sprintf("Emojis are %s. It couldn't be saved for next time: %v.", value, err)
		}
	}
	if !s.emojis.on {
		return "Emojis are off. Type “emojis on” to show how a line lands beside it."
	}
	if s.emojis.both {
		return "Emojis are pictures and text faces together: beside a line, how it landed. 😄 ¯\\_(ツ)_/¯ Type “emojis on” or “emojis faces” for one of them, or “emojis off” to leave them out."
	}
	if s.emojis.faces {
		return "Emojis are text faces: beside a line, how it landed. ¯\\_(ツ)_/¯ Type “emojis on” for pictures, “emojis both” for the two together, or “emojis off” to leave them out."
	}
	return "Emojis are on: beside a line, how it landed. 😄 Type “emojis faces” for text faces, “emojis both” for the two together, or “emojis off” to leave them out."
}

// curled gives the screen one kind of apostrophe, the curly one that goes
// with the curly speech marks: the catalog's lines were written with both,
// so a scene read "I haven’t the time" beside "I'd like that." (owner, 24
// December 2026: "make sure all the punctuation is the best fit"). Only an
// apostrophe between two letters turns, as in don't or O'Brien. A typed
// command shown back ("> ...") stays as typed, and so does a line holding a
// released brace, which may be code (word_slots.go).
func curled(text string) string {
	if !strings.Contains(text, "'") || strings.ContainsAny(text, "\uE000\uE001") {
		return text
	}
	lines := strings.SplitAfter(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "> ") {
			continue
		}
		r := []rune(line)
		for j := 1; j+1 < len(r); j++ {
			if r[j] == '\'' && unicode.IsLetter(r[j-1]) && unicode.IsLetter(r[j+1]) {
				r[j] = '’'
			}
		}
		lines[i] = string(r)
	}
	return strings.Join(lines, "")
}
