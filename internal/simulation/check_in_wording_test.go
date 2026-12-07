// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestCheckInAccountPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < checkInAccountWordingVersion || b.Phrases["check-in-repeat"] == "" || b.Phrases["confront-reply-confessed"] == "" {
		t.Fatal("missing check-in account phrases", b.ContentVersion)
	}
	if b.repeatWords() != "Could you say that again? I missed what you said." {
		t.Fatal("repeat wording", b.repeatWords())
	}
	if b.checkInStatePhrase(doingFine) != "felt fine" {
		t.Fatal("check-in state wording")
	}
}
