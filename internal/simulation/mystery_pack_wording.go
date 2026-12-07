// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

const mysteryPackWordingVersion = 176

func (b *Town) mysteryPackPhraseIDs() []string {
	if b.Content == nil {
		return nil
	}
	var ids []string
	for _, w := range b.Content.Weapons {
		ids = append(ids, "weapon-harm-"+w.ID, "weapon-trace-"+w.ID)
		if w.Look != "" {
			ids = append(ids, "weapon-look-"+w.ID)
		}
	}
	for _, m := range b.Content.Motives {
		ids = append(ids, "motive-"+m.ID)
	}
	return ids
}

func (b *Town) weaponHarmText(w Weapon) string {
	return b.phrase("weapon-harm-"+w.ID, w.Harm)
}

func (b *Town) weaponTraceText(w Weapon) string {
	return b.phrase("weapon-trace-"+w.ID, w.Trace)
}

func (b *Town) weaponLookLine(w Weapon) string {
	if w.Look == "" {
		return ""
	}
	return b.fillPhrase("weapon-look-"+w.ID, "It's "+w.Look, map[string]string{"look": w.Look})
}

func (b *Town) catalogMotiveText(motiveID, fallback, victimName string) string {
	return b.fillPhrase("motive-"+motiveID, fallback, map[string]string{"victim": victimName})
}
