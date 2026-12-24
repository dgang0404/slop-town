// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

func TestAPackBringsItsOwnLines(t *testing.T) {
	lines, err := ComposeContent([]Pack{{
		Ref:   PackRef{ID: "plain-lines", Version: 1},
		Lines: map[string]string{"plain-hello": "A quiet hello."},
	}})
	if err != nil {
		t.Fatal(err)
	}
	c := townWith(t, 42, TownVillage, 0, -1, lines)
	b := c.town
	if b.Phrases["plain-hello"] != "A quiet hello." || b.packLine("plain-hello", "fallback") != "A quiet hello." {
		t.Fatalf("pack line missing: %q", b.Phrases["plain-hello"])
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	again, err := RestoreTown(data, "town", c.clock)
	if err != nil {
		t.Fatal(err)
	}
	if again.Content.Lines["plain-hello"] != "A quiet hello." {
		t.Fatal(again.Content.Lines)
	}
}

func TestPackLinesAreChecked(t *testing.T) {
	for _, lines := range []map[string]string{
		{"Bad": "no"},
		{"ok": ""},
		{"ok": " leading"},
		{"ok~warm": "a voice"},
		{"words-Bad_list": "a|b"},
		{"other-emoji_close": "a|b"},
		{"words-gaps": "a||b"},
	} {
		if _, err := ComposeContent([]Pack{{Ref: PackRef{ID: "plain-lines", Version: 1}, Lines: lines}}); err == nil {
			t.Fatalf("accepted %v", lines)
		}
	}
	taken, err := ComposeContent([]Pack{{
		Ref:   PackRef{ID: "plain-lines", Version: 1},
		Lines: map[string]string{"reply-no-news": "Already told."},
	}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 7, TownVillage, 0, -1, nil).town
	b.Content = taken
	if err := b.applyPackLines(); err == nil {
		t.Fatal("a pack line replaced a catalog line")
	}
	own, err := ComposeContent([]Pack{{
		Ref:   PackRef{ID: "plain-lines", Version: 1},
		Lines: map[string]string{"words-emoji_close": "😏|😈", "words-long_list": strings.Repeat("A word for this list, written out to make it long|", 9) + "end"},
	}})
	if err != nil {
		t.Fatal("a pack's own word list:", err)
	}
	b = townWith(t, 7, TownVillage, 0, -1, nil).town
	b.Content = own
	if err := b.applyPackLines(); err != nil || !slices.Equal(b.wordList("emoji_close"), []string{"😏", "😈"}) {
		t.Fatal("the pack's list:", err, b.wordList("emoji_close"))
	}
}

func TestAnAdultMarkIsSavedWithThePack(t *testing.T) {
	lines, err := ComposeContent([]Pack{{Ref: PackRef{ID: "plain-adult", Version: 1}, Adult: true}})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 3, TownVillage, 0, -1, lines).town
	if len(b.Content.AdultPacks) != 1 || b.Content.AdultPacks[0] != "plain-adult" {
		t.Fatal(b.Content.AdultPacks)
	}
}
