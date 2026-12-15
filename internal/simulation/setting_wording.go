// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

var settingPhraseIDs []string

func init() {
	for _, line := range settingLines {
		settingPhraseIDs = append(settingPhraseIDs, "setting-"+line.ID)
	}
}

func (b *Town) settingText(line SettingLine) string {
	place := "town"
	if b.Town == TownVillage {
		place = "village"
	}
	vars := map[string]string{"place": place, "street": b.StreetName()}

	return b.fillPhrase("setting-"+line.ID, line.Text, vars)
}
