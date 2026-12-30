// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"maps"
	"os"

	"github.com/dgang0404/slop-town/internal/storage"
)

// Settings go with the save (owner, 23 December 2026). Each save keeps its
// own font, text size, palette, clock, tips, colours, emojis, braces round
// slotted words, how much is shown, and the developer settings. The settings
// file (settings.json) keeps the ones last used, which a new game starts
// with. Only "opens in" stays for the whole game, since it's chosen before
// any save is picked. The terminal reads and writes a save's settings through
// storage, as one view setting.

const saveSettingsKey = "settings"

// wholeGameSettings are kept for the whole game on this computer, never in a save.
var wholeGameSettings = map[string]bool{"opens_in": true}

var (
	settingsSave  string         // The save whose settings are in use, or "".
	savedSettings map[string]any // That save's own settings, once it has them.
)

// useSaveSettings makes a save's settings the ones in use. A save that has
// none yet takes the ones last used, and keeps them from then on.
func useSaveSettings(path string) {
	settingsSave, savedSettings = path, nil
	if path == "" {
		return
	}
	if _, err := os.Stat(path); err != nil {
		return // A new game, not saved yet: the last used, until it is.
	}
	if raw, err := storage.ViewSetting(path, saveSettingsKey); err == nil && raw != "" {
		var own map[string]any
		if json.Unmarshal([]byte(raw), &own) == nil {
			savedSettings = own
			return
		}
	}
	own := fileSettings()
	delete(own, "slots") // Wording marks are opt-in for each town.
	for key := range wholeGameSettings {
		delete(own, key)
	}
	if keepSaveSettings(path, own) == nil {
		savedSettings = own
	}
}

func keepSaveSettings(path string, own map[string]any) error {
	data, err := json.Marshal(own)
	if err != nil {
		return err
	}
	return storage.SetViewSetting(path, saveSettingsKey, string(data))
}

// fileSettings is the settings file as it stands: the ones last used.
func fileSettings() map[string]any {
	all := map[string]any{}
	if path, err := settingsPath(); err == nil {
		if data, err := os.ReadFile(path); err == nil {
			json.Unmarshal(data, &all)
		}
	}
	return all
}

// settingsData is the settings in use, as the settings file's JSON: the
// save's own over the ones last used.
func settingsData() []byte {
	all := fileSettings()
	for key, value := range savedSettings {
		if !wholeGameSettings[key] {
			all[key] = value
		}
	}
	data, _ := json.Marshal(all)
	return data
}

// keepInSave puts changed settings into the save in use, if there is one.
func keepInSave(changed map[string]any) error {
	if settingsSave == "" {
		return nil
	}
	if _, err := os.Stat(settingsSave); err != nil {
		return nil // Not saved yet: it takes the file's when it is.
	}
	own := maps.Clone(savedSettings)
	if own == nil {
		own = map[string]any{}
	}
	for key, value := range changed {
		if !wholeGameSettings[key] {
			own[key] = value
		}
	}
	if err := keepSaveSettings(settingsSave, own); err != nil {
		return err
	}
	savedSettings = own
	return nil
}
