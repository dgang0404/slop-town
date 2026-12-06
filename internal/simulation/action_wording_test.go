// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

func TestKneadPhrasesSeed42(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	if c.bakery.ContentVersion < longActionWordingVersion || c.bakery.Phrases["knead-dense"] == "" || c.bakery.Phrases["long-finish-kneading"] == "" {
		t.Fatal("missing saved action phrases", c.bakery.ContentVersion, c.bakery.Phrases)
	}
	if got := c.bakery.longFinishMessage(ActionKnead); got != "You finish kneading." {
		t.Fatal(got)
	}
	if got := c.bakery.kneadMessage(false); got != "You knead the dough into a dense loaf." {
		t.Fatal(got)
	}
	if got := c.bakery.kneadNeedBench(); !strings.Contains(got, "prep bench") {
		t.Fatal(got)
	}
	_, err := lexicon.CommandHints()
	if err != nil {
		t.Fatal(err)
	}
}