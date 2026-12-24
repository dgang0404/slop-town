// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dgang0404/slop-town/internal/view"
)

// Slot resolution (owner, 20 December 2026: "it's like our game graphics,
// like high resolution and low resolution … for choose your words carefully
// the user can choose the resolution, high, medium, low, in which they can
// choose their words that would be slotted"; and "character creation should
// be maximum slots"). How many words the player gets to flip when choosing
// their words carefully in talk (careful_talk.go): every one on high, the
// first in a line (its main word) on medium, none on low, where the ways of
// asking are said as they come. The new game's looks always flip every word.
// Townsfolk are untouched by it. Kept with the other settings, high unless
// changed.

const (
	resolutionHigh   = "high"
	resolutionMedium = "medium"
	resolutionLow    = "low"
	resolutionWord   = "slot resolution"
)

var resolutions = []string{resolutionHigh, resolutionMedium, resolutionLow}

func slotResolution() string {
	var saved struct {
		Resolution string `json:"slot_resolution"`
	}
	json.Unmarshal(settingsData(), &saved) // The save's own, over the last used (save_settings.go).
	for _, r := range resolutions {
		if saved.Resolution == r {
			return r
		}
	}
	return resolutionHigh
}

// slotsShown is how many of a line's n words the player may flip.
func slotsShown(n int) int {
	switch slotResolution() {
	case resolutionLow:
		return 0
	case resolutionMedium:
		return min(n, 1)
	}
	return n
}

// saveResolution keeps a resolution for next time, and says what it means.
func saveResolution(value string) (string, error) {
	value = strings.TrimSpace(strings.ToLower(value))
	found := false
	for _, r := range resolutions {
		found = found || r == value
	}
	if !found {
		return "", fmt.Errorf("Choose high, medium or low.")
	}
	return resolutionSays(value), saveSettings(map[string]any{"slot_resolution": value})
}

func resolutionSays(value string) string {
	switch value {
	case resolutionLow:
		return "Slot resolution is low: when you choose your words carefully, there are no words to flip."
	case resolutionMedium:
		return "Slot resolution is medium: when you choose your words carefully, you can flip the main word in a line."
	}
	return "Slot resolution is high: when you choose your words carefully, you can flip every word that has others."
}

// setResolution answers "slot resolution" and "slot resolution high" and the rest.
func (s townSession) setResolution(line string) string {
	value := strings.TrimSpace(strings.TrimPrefix(line, resolutionWord))
	if value == "" {
		return resolutionSays(slotResolution()) + " Type “slot resolution high”, “medium” or “low” to change it."
	}
	said, err := saveResolution(value)
	if said == "" {
		return err.Error()
	}
	if err != nil {
		return fmt.Sprintf("%s It couldn't be saved for next time: %v.", said, err)
	}
	return said
}

// resolutionMenu is the setting's place in Settings.
func resolutionMenu() menuChoice {
	now := slotResolution()
	c := menuChoice{label: "Slot resolution: " + now + "…" + noteMark + "how much of a line you can change when you choose your words"}
	for _, r := range resolutions {
		if r != now {
			c.items = append(c.items, explained("Slot resolution "+r, resolutionWord+" "+r, strings.ToLower(strings.TrimSuffix(strings.SplitN(resolutionSays(r), ": ", 2)[1], "."))))
		}
	}
	return c
}

// resolutionField is the setting on the new-game screen, beside where the
// game opens: a setting, not a choice the seed could make.
func resolutionField() view.StartField {
	now := slotResolution()
	f := view.StartField{Group: "Next time", Title: "Slot resolution", Says: now,
		Note: "How many words you can flip when you choose your words carefully in talk: every one on high, the main one on medium, none on low. Making your character always offers every word."}
	for _, o := range [][2]string{{"High: every word that has others", resolutionHigh}, {"Medium: the main word in a line", resolutionMedium}, {"Low: whole lines only", resolutionLow}} {
		f.Options = append(f.Options, view.StartOption{Label: o[0], Value: resolutionWord + " " + o[1], Ticked: now == o[1]})
	}
	return f
}
