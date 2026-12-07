// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestDialogueShellPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < dialogueShellWordingVersion || b.Phrases["dialogue-say-reply"] == "" || b.Phrases["dialogue-table-ask-reply"] == "" {
		t.Fatal("missing dialogue shell phrases", b.ContentVersion)
	}
	if b.sayReplyMessage("clerk", "Hello.", "Hi.") != "You say, “Hello.”\nThe clerk replies, “Hi.”" {
		t.Fatal("dialogue shell wording")
	}
	if b.tableAskSilentMessage("Anyone?") != "You ask the table, “Anyone?”\nNobody at the table answers." {
		t.Fatal("table ask silent")
	}
}
