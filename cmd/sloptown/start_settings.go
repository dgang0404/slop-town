// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/view"
)

// The settings, right at the top of the new-game screen (owner, 28 December
// 2026): how the page looks, emojis, where the game opens and how many words
// can be flipped. They change at once, and are kept like the same ones in play.

func (l *lineInput) settingsField() view.StartField {
	style, emojis := readStyle(), "faces"
	if e := emojisWanted(); !e.on {
		emojis = "off"
	} else if !e.faces {
		emojis = "on"
	}
	f := view.StartField{Title: "Settings", Note: "These change straight away, and you can change them again any time you're playing."}
	pick := func(title, word, now string, options [][2]string) {
		field := view.StartField{Title: title}
		for _, o := range options {
			field.Options = append(field.Options, view.StartOption{Label: o[1], Value: word + " " + o[0], Ticked: o[0] == now})
			if o[0] == now {
				field.Says, _, _ = strings.Cut(strings.ToLower(o[1]), ",")
			}
		}
		if field.Says == "the usual" {
			field.Says = "the usual font"
		}
		if f.Says != "" {
			f.Says += ", "
		}
		f.Says += field.Says
		f.Fields = append(f.Fields, field)
	}
	if l.web != nil { // A terminal keeps its own colours and letters.
		var colours, letters, sizes [][2]string
		for _, p := range palettes {
			colours = append(colours, [2]string{p.id, p.name + ", " + p.about})
		}
		for _, t := range fonts {
			letters = append(letters, [2]string{t.id, t.name + ", " + t.about})
		}
		for _, size := range textSizes {
			sizes = append(sizes, [2]string{size, capitalized(size) + " text"})
		}
		pick("Colours", "palette", style.Palette, colours)
		pick("Text size", "text", style.Size, sizes)
		pick("Font", "font", style.Font, letters)
	}
	pick("Emojis", "emojis", emojis, [][2]string{{"faces", "Text faces, such as ¯\\_(ツ)_/¯"}, {"on", "Picture emojis, such as 😄"}, {"both", "Both, a picture and a text face"}, {"off", "No emojis, the words alone"}})
	opens, flips := opensField(), resolutionField()
	opens.Group, flips.Group = "", ""
	f.Fields = append(f.Fields, opens, flips)
	return f
}

// startSetting changes one of them from the new-game screen, and says what it
// is now.
func (l *lineInput) startSetting(line string) (string, bool) {
	line = strings.ToLower(strings.TrimSpace(line))
	word, value, _ := strings.Cut(line, " ")
	s := townSession{web: l.web}
	switch {
	case value == "":
		return "", false // Not these: the menu answers it.
	case l.web != nil && word == "palette":
		return s.setPalette(line), true
	case l.web != nil && (word == "font" || word == "text"):
		return s.setFont(line), true
	case word == "emojis" && slices.Contains([]string{"on", "faces", "both", "off"}, value):
		s.emojis = emojisWanted()
		return s.setEmojis(line), true
	}
	return "", false
}
