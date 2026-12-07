// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

const settingWordingVersion = 161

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
	if b.ContentVersion >= settingWordingVersion {
		return b.fillPhrase("setting-"+line.ID, line.Text, vars)
	}
	return strings.NewReplacer("{place}", place, "{street}", b.StreetName()).Replace(line.Text)
}
