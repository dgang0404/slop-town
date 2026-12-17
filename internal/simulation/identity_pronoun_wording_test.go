// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestIdentityPronounPhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["overhear-nearby"] == "" {
		t.Fatal("missing identity pronoun phrases", b.ContentVersion)
	}
	baker := workerID(t, b, 0)
	want := capitalize(b.pronounSubject(baker)) + " isn't breathing"
	if b.pronounSubject(baker) == "they" {
		want = "They aren't breathing"
	}
	if b.notBreathing(baker) != want {
		t.Fatal("not breathing line", b.notBreathing(baker), want)
	}
	if b.overhearNearby() != "You catch words nearby: " {
		t.Fatal("overhear nearby")
	}
}
