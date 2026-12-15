// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestPlayerMomentPhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["moment-sleep-begin"] == "" || b.Phrases["moment-examine-find"] == "" {
		t.Fatal("missing player moment phrases", b.ContentVersion)
	}
	if b.sleepBeginMessage() != sleepMessage {
		t.Fatal("sleep begin")
	}
	if b.examineFindPrefix("porter", "standing") != "You find the porter standing" {
		t.Fatal("examine find prefix")
	}
}
