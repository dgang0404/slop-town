// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestMysteryPackPhrasesLoadFromCatalog(t *testing.T) {
	b := mysteryTown(t, 42).town
	if b.ContentVersion < mysteryPackWordingVersion || b.Phrases["weapon-harm-rolling-pin"] == "" || b.Phrases["motive-debt"] == "" {
		t.Fatal("missing mystery pack phrases", b.ContentVersion)
	}
	w, ok := b.weaponKind(SpatialEntity{Weapon: "rolling-pin"})
	if !ok {
		t.Fatal("missing rolling pin")
	}
	if got := b.weaponHarmText(w); got != b.phrase("weapon-harm-rolling-pin", w.Harm) {
		t.Fatal("weapon harm wording", got)
	}
	if got := b.weaponLookLine(w); got == "" || got != b.fillPhrase("weapon-look-rolling-pin", "It's "+w.Look, map[string]string{"look": w.Look}) {
		t.Fatal("weapon look wording", got)
	}
}
