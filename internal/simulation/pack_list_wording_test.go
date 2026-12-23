// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

func TestPackListPhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["basement-reason-flood"] == "" || b.Phrases["keepsake-use-pocket-mirror"] == "" {
		t.Fatal("missing pack list phrases", b.ContentVersion)
	}
	b.Home = &Home{Owner: b.playerID(), Host: "town/clerk", Reason: basementReasons[0].ID}
	story := b.homeStoryText(basementReasons[0])
	if !strings.Contains(story, b.Entities["town/clerk"].Name) {
		t.Fatal("home story wording", story)
	}
	if got := b.keepsakeUseLine(keepsakes[0]); !b.saidAs("keepsake-use-"+keepsakes[0].ID, got) { // In whichever words it drew.
		t.Fatal("keepsake use wording")
	}
}
