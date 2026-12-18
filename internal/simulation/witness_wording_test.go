// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestWitnessPhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["observed-verb-open"] == "" || b.Phrases["chronicle-batch-dense"] == "" {
		t.Fatal("missing witness wording phrases", b.ContentVersion)
	}
	if b.observedActionVerb(ActionOpen) != "open" || b.batchQualityWord(denseBatch) != b.Phrases["chronicle-batch-dense"] {
		t.Fatal("witness wording")
	}
	if b.Phrases["witness-perceived-clause"] == "" || b.Phrases["expression-memory-flushed"] == "" {
		t.Fatal("missing expression and perceived-clause phrases")
	}
	if b.expressionMemoryPhrase(flushed) != "'s face redden." {
		t.Fatal("expression memory wording")
	}
}
