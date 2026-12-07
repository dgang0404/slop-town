// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestTableSocialPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < tableSocialWordingVersion || b.Phrases["complaint-body"] == "" || b.Phrases["table-talk-question"] == "" {
		t.Fatal("missing table social phrases", b.ContentVersion)
	}
	if b.tableTalkQuestion() != "Shall we come back after closing?" {
		t.Fatal("table talk wording", b.tableTalkQuestion())
	}
}
