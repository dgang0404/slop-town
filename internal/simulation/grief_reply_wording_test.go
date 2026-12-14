// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestGriefReplyPhrasesLoadFromCatalog(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	if !b.sized() || b.Phrases["grief-reply-quiet-1"] == "" {
		t.Fatal("missing grief reply phrases", b.ContentVersion)
	}
	got := b.griefReplyLine(griefQuiet, 1)
	if got != "I know. I can't say much yet." {
		t.Fatal("grief reply line", got)
	}
}
