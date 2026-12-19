// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "strings"

var playerMomentPhraseIDs = []string{
	"moment-sleep-begin",
	"moment-examine-find", "moment-examine-not-breathing", "moment-examine-detail-there",
	"moment-examine-detail-comma", "moment-examine-weapon-look",
	"moment-examine-tool-in-drawer", "moment-examine-tool-missing",
	"moment-accuse-line", "examine-go-closer", "examine-too-dim", "examine-plain",
}

func (b *Town) sleepBeginMessage() string {
	return b.phrase("moment-sleep-begin", sleepMessage)
}

func (b *Town) examineFindPrefix(name, state string) string {
	// With nothing to say of its state, no space is left before what follows.
	return strings.TrimRight(b.fillPhrase("moment-examine-find", "You find the "+name+" "+state, map[string]string{"name": name, "state": state}), " ")
}

func (b *Town) examineNotBreathingSuffix(breath string) string {
	return b.fillPhrase("moment-examine-not-breathing", ". "+breath, map[string]string{"breath": breath})
}

func (b *Town) examineDetailThereSuffix(detail string) string {
	return b.fillPhrase("moment-examine-detail-there", ". There's "+detail, map[string]string{"detail": detail})
}

func (b *Town) examineDetailCommaSuffix(detail string) string {
	return b.fillPhrase("moment-examine-detail-comma", ", "+detail, map[string]string{"detail": detail})
}

func (b *Town) examineWeaponLookSuffix(look string) string {
	return b.fillPhrase("moment-examine-weapon-look", ". "+look, map[string]string{"look": look})
}

func (b *Town) examineToolInDrawerSuffix() string {
	return b.phrase("moment-examine-tool-in-drawer", ". The requested tool is in the drawer")
}

func (b *Town) examineToolMissingSuffix() string {
	return b.phrase("moment-examine-tool-missing", ". The requested tool is missing from the open drawer")
}

func (b *Town) accuseLineMessage(accused, where, weapon string) string {
	fallback := "You tell " + accused + ", “It was you, " + where + ", with the " + weapon + ".”"
	return b.fillPhrase("moment-accuse-line", fallback, map[string]string{
		"accused": accused, "where": where, "weapon": weapon,
	})
}
