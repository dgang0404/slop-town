// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dgang0404/slop-town/internal/view"
)

// Choosing a font (docs/plans/terminal.md). The page carries a few open fonts
// of its own. A terminal's font belongs to the terminal, so there the game only
// says which suit it and how to set one. The choice is the player's, kept with
// their settings on this machine and not with the town.

type fontChoice struct{ id, name, about string }

var fonts = []fontChoice{
	{"usual", "The usual", "the page's own mix"},
	{"atkinson", "Atkinson Hyperlegible", "made for low vision"},
	{"opendyslexic", "OpenDyslexic", "made for readers with dyslexia"},
	{"plex", "IBM Plex Mono", "every letter the same width"},
	{"garamond", "EB Garamond", "like a printed book"},
}

var textSizes = []string{"normal", "large", "larger"}

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sloptown", "settings.json"), nil
}

// readStyle is the player's saved font and text size, or the usual ones.
func readStyle() view.Style {
	var s view.Style
	json.Unmarshal(settingsData(), &s) // The save's own, over the last used (save_settings.go).
	if !slices.ContainsFunc(fonts, func(f fontChoice) bool { return f.id == s.Font }) {
		s.Font = fonts[0].id
	}
	if !slices.Contains(textSizes, s.Size) {
		s.Size = textSizes[0]
	}
	if !slices.ContainsFunc(palettes, func(p paletteChoice) bool { return p.id == s.Palette }) {
		s.Palette = palettes[0].id
	}
	if s.Sound == "" {
		s.Sound = "on" // Until it's turned off (owner, 28 December 2026).
	}
	return s
}

func saveStyle(s view.Style) error {
	return saveSettings(map[string]any{"font": s.Font, "size": s.Size, "palette": s.Palette})
}

func saveSettings(changed map[string]any) error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	// Anything else in the file is kept.
	all := map[string]any{}
	if data, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(data, &all) != nil {
			return errors.New("the settings file can't be read")
		}
	}
	maps.Copy(all, changed)
	if err := keepInSave(changed); err != nil { // And in the save in use (save_settings.go).
		return err
	}
	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

const terminalFonts = `The font in this terminal is the terminal's own, so the game can't change it. These free ones suit it, and keep the maps straight since every letter is the same width:
  Atkinson Hyperlegible Mono: made for low vision. fonts.google.com/specimen/Atkinson+Hyperlegible+Mono
  OpenDyslexic Mono: made for readers with dyslexia. opendyslexic.org
  IBM Plex Mono: clear and open. fonts.google.com/specimen/IBM+Plex+Mono
  JetBrains Mono: tall letters, easy to tell apart. jetbrains.com/lp/mono
Install one, then choose it in the terminal's settings:
  GNOME Terminal: Preferences, your profile, Text, Custom font.
  Konsole: Settings, Edit Current Profile, Appearance, Choose.
  macOS Terminal: Settings, Profiles, Text, Font, Change.
  Windows Terminal: Settings, your profile, Appearance, Font face.
A larger size and wider line spacing, in the same place, often help as much as the font. A screen reader reads the game the same in any of them.`

// setFont answers "font", "font NAME" and "text SIZE".
func (s townSession) setFont(line string) string {
	if s.web == nil {
		return terminalFonts
	}
	style := readStyle()
	verb, value, _ := strings.Cut(line, " ")
	switch {
	case value == "":
		return s.saysFont(style) + " Choose one in Settings, or type font and its name.\n" + terminalFonts
	case verb == "font":
		i := slices.IndexFunc(fonts, func(f fontChoice) bool { return f.id == value || strings.EqualFold(f.name, value) })
		if i < 0 {
			return "There's no font called " + value + " here."
		}
		style.Font = fonts[i].id
	case !slices.Contains(textSizes, value):
		return "Text can be normal, large or larger."
	default:
		style.Size = value
	}
	s.web.SetStyle(style)
	if s.refreshMap != nil {
		s.refreshMap()
	}
	if err := saveStyle(style); err != nil {
		return s.saysFont(style) + fmt.Sprintf(" It couldn't be saved for next time: %v.", err)
	}
	return s.saysFont(style)
}

func (s townSession) saysFont(style view.Style) string {
	i := slices.IndexFunc(fonts, func(f fontChoice) bool { return f.id == style.Font })
	return fmt.Sprintf("The page's font is %s, and its text is %s.", fonts[i].name, style.Size)
}

func fontMenu(web bool) []menuChoice {
	if !web {
		return []menuChoice{explained("Fonts that suit the game", "font", "free ones to set in the terminal's own settings")}
	}
	var names, sizes []menuChoice
	for _, f := range fonts {
		names = append(names, menuChoice{label: f.name + ", " + f.about, value: "font " + f.id})
	}
	for _, size := range textSizes {
		sizes = append(sizes, menuChoice{label: capitalized(size), value: "text " + size})
	}
	var colours []menuChoice
	for _, p := range palettes {
		colours = append(colours, menuChoice{label: p.name + ", " + p.about, value: "palette " + p.id})
	}
	return []menuChoice{opens("The page's font", "including two that are easier to read", names), opens("The page's text size", "normal, large or larger", sizes), opens("The page's colours", "six palettes, the terminal's colours with them", colours), explained("Fonts for a terminal", "font", "free ones to set in the terminal's own settings")}
}

// Colour palettes for the page (owner, 23 December 2026): the dark green
// first, and six more. Kawaii is the usual one now (owner, 28 December 2026).
// Each sets the page's colours and the colours
// of the terminal shown on it together (view.css).
type paletteChoice struct{ id, name, about string }

var palettes = []paletteChoice{
	{"kawaii", "Kawaii", "pastel pinks, mints and lilacs, the usual"},
	{"kawaii-dark", "Kawaii dark", "the same sweets with the lights off"},
	{"dark", "Dark mode", "dark green, easy on the eyes"},
	{"light", "Light", "dark text on a warm paper page"},
	{"contrast", "High contrast", "black and white with strong bright highlights, for low vision"},
	{"colour-blind", "Colour-blind safe", "names, speech and places easy to tell apart with the common kinds of colour blindness"},
	{"night", "Night", "dim warm browns for late at night"},
}

// setPalette answers "palette" and "palette NAME".
func (s townSession) setPalette(line string) string {
	if s.web == nil {
		return "The palettes colour the page; this terminal keeps its own colours, set in its own settings."
	}
	style := readStyle()
	_, value, _ := strings.Cut(line, " ")
	says := func() string {
		i := slices.IndexFunc(palettes, func(p paletteChoice) bool { return p.id == style.Palette })
		return "The page's colours are " + strings.ToLower(palettes[i].name) + "."
	}
	if value == "" {
		var names []string
		for _, p := range palettes {
			names = append(names, p.id)
		}
		return says() + " Type palette and one of: " + strings.Join(names, ", ") + "."
	}
	i := slices.IndexFunc(palettes, func(p paletteChoice) bool {
		return p.id == value || strings.EqualFold(p.name, value) || p.id == "kawaii" && value == "usual"
	})
	if i < 0 {
		return "There's no palette called " + value + " here."
	}
	style.Palette = palettes[i].id
	s.web.SetStyle(style)
	if s.refreshMap != nil {
		s.refreshMap()
	}
	if err := saveStyle(style); err != nil {
		return says() + fmt.Sprintf(" It couldn't be saved for next time: %v.", err)
	}
	return says()
}
