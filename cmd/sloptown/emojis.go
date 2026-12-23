// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

// Emojis, for how a line lands (owner, 21 December 2026): the town fills
// them from the lexicon's lists, beside the words; this switch leaves them
// out. They're on unless turned off, kept with the player's settings.
type emojiSetting struct{ on bool }

func (e *emojiSetting) showing() bool { return e == nil || e.on }

func emojisWanted() bool {
	var saved struct{ Emojis string }
	if path, err := settingsPath(); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			json.Unmarshal(data, &saved)
		}
	}
	return saved.Emojis != "off"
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

// setEmojis answers "emojis", "emojis on" and "emojis off".
func (s townSession) setEmojis(line string) string {
	if s.emojis == nil {
		return "Emojis follow your settings when you play."
	}
	_, value, _ := strings.Cut(line, " ")
	if value != "" {
		s.emojis.on = value == "on"
		if err := saveSettings(map[string]any{"emojis": value}); err != nil {
			return fmt.Sprintf("Emojis are %s. It couldn't be saved for next time: %v.", value, err)
		}
	}
	if !s.emojis.on {
		return "Emojis are off. Type “emojis on” to show how a line lands beside it."
	}
	return "Emojis are on: beside a line, how it landed. 😄 Type “emojis off” to leave them out."
}
