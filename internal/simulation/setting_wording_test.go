// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestSettingLinesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, 0, nil).town
	if b.ContentVersion < settingWordingVersion || b.Phrases["setting-everyday-hours"] == "" {
		t.Fatal("setting phrases")
	}
	if got := b.settingLine(settingWorld); got == "" || got == "Present day. An ordinary {place}, where everyone knows the baker's hours." {
		t.Fatal(got)
	}
}
