// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestIdentityPronounPhrasesLoadFromCatalog(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if b.ContentVersion < identityPronounWordingVersion || b.Phrases["overhear-nearby"] == "" {
		t.Fatal("missing identity pronoun phrases", b.ContentVersion)
	}
	const baker = "town/baker"
	want := "He isn't breathing"
	if b.subjectFrom(narrationPronounVersion, baker) == "they" {
		want = "They aren't breathing"
	}
	if b.notBreathing(baker) != want {
		t.Fatal("not breathing line", b.notBreathing(baker), want)
	}
	if b.overhearNearby() != "You catch words nearby: " {
		t.Fatal("overhear nearby")
	}
}
