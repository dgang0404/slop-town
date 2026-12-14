// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

func TestJournalProsePhrasesSeed42(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	if !c.town.sized() || c.town.Phrases["journal-wait"] == "" {
		t.Fatal("missing journal prose phrases", c.town.ContentVersion)
	}
	if got := c.town.JournalWaitLine(1); got != "I waited." {
		t.Fatal(got)
	}
	lines := JournalSpeechLines(c.town, JournalSpeech{With: "clerk", Words: "Hello?", Reply: "Hi.", IStarted: true, Asked: true})
	if len(lines) != 2 || lines[0] != "I asked the clerk, “Hello?”" || lines[1] != "The clerk replied, “Hi.”" {
		t.Fatal(lines)
	}
	if got := JournalSpeechLines(c.town, JournalSpeech{With: "clerk", Words: "Hello?", Asked: true}); len(got) != 1 || got[0] != "The clerk asked me, “Hello?”" {
		t.Fatal(got)
	}
	old := &Town{ContentVersion: latestContentVersion} // Without the catalog's phrases.
	if got := JournalSpeechLines(old, JournalSpeech{With: "clerk", Words: "Hello?", Reply: "Hi.", IStarted: true, Asked: true}); len(got) != 2 || got[0] != "I asked the clerk, “Hello?”" {
		t.Fatal("fallback", got)
	}
	if got := c.town.fillPhrase("narr-inside-lies", "Inside lies x.", map[string]string{"item": "a spoon"}); got != "Inside lies a spoon." {
		t.Fatal("container reveal phrase", got)
	}
	if got := old.phrase("narr-inside-lies", "fallback"); got != "fallback" {
		t.Fatal("old town should keep container fallback", got)
	}
}
