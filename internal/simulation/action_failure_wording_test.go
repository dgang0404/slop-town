// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestActionFailurePhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < actionFailureWordingVersion || b.Phrases["fail-target-unavailable"] == "" || b.Phrases["fail-already-inside-bakery"] == "" {
		t.Fatal("missing action failure phrases", b.ContentVersion)
	}
	if b.targetUnavailable().message != "You can't reach that target." {
		t.Fatal("target unavailable wording", b.targetUnavailable().message)
	}
	if b.invalidRequest("fail-listen-args", "Listen takes no arguments.").message != "Listen takes no arguments." {
		t.Fatal("invalid request wording")
	}
	if b.lineUnavailable().message != "That line is no longer available." {
		t.Fatal("line unavailable wording", b.lineUnavailable().message)
	}
	if b.introAlreadyKnowsFailure("town/clerk").message == "" {
		t.Fatal("intro already knows wording")
	}
}
