// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestReceiptScenePhrasesLoadedOnSizedTown(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() {
		t.Fatal("content version", b.ContentVersion)
	}
	for kind := range receiptDescriptions {
		id := scenePhraseID(kind)
		body := b.Phrases[id]
		if body == "" {
			t.Fatal("missing scene phrase", id, kind)
		}
		if got := b.perceptionDescription(kind); !b.slotMatcher(fillVars(body, map[string]string{"workplace": b.Workplace()})).MatchString(got) || !b.saidAs(id, got) {
			t.Fatal("perception line", kind, got, body)
		}
	}
}
