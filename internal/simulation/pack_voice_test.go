// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/storage/lexicon"
)

// A pack tells catalog lines in its own voice; later packs win; placeholders
// stay; only voices and gestures can be left out.
func TestPacksTellLinesInTheirVoice(t *testing.T) {
	t.Parallel()
	tense := Pack{Ref: PackRef{"tense", 1}, Voice: map[string]string{
		"reply-no-news": "Nothing. I've kept my head down.", "gesture-reply-no-news~plain": "glances over a shoulder",
		"reply-no-news~chatty": "", "dialogue-ask-reply": "You ask, “{words}”\n“{reply}” says the {name}.",
	}}
	folksy := Pack{Ref: PackRef{"folksy", 1}, Voice: map[string]string{"reply-no-news": "Not a whisper, I'm afraid."}}
	lists, err := ComposeContent([]Pack{tense, folksy})
	if err != nil {
		t.Fatal(err)
	}
	b := townWith(t, 42, TownVillage, 0, 0, lists).town
	if got := b.noMemoryReply("news"); got != "Not a whisper, I'm afraid." {
		t.Fatal("the later pack's line didn't win", got)
	}
	if got := b.replyGesture("reply-no-news", "curt", player, 1); got != "doesn't look up" {
		t.Fatal("a line the packs left alone changed", got)
	}
	if b.phrase("reply-no-news~chatty", "") != "" {
		t.Fatal("a voice left out is still there")
	}
	if got := b.askReplyMessage("porter", "What's up?", "Not much."); got != "You ask, “What's up?”\n“Not much.” says the porter." {
		t.Fatal(got)
	}
	for _, bad := range []map[string]string{
		{"reply-no-news": ""},                    // Only a voice or gesture can be left out.
		{"Reply No News": "Hm."},                 // Not a line id.
		{"reply-no-news": "Ask {someone} else."}, // A placeholder the line doesn't fill.
		{"no-such-line": "Hm."},                  // Not a line this game tells.
		{"reply-no-news": " Leading space."},     // Not clean text.
	} {
		lists, err := ComposeContent([]Pack{{Ref: PackRef{"bad", 1}, Voice: bad}})
		if err == nil {
			_, err = (TownSetup{Difficulty: Hard, Practice: true, SecondTable: true, MinuteClock: true, Workplace: lexicon.Workplace, Furnishings: lexicon.Furnishings, FoodCatalog: lexicon.Food, RoomFixtures: lexicon.RoomFixtures, Phrases: lexicon.Pattern, Pronouns: lexicon.Pronouns, PlayerProfile: lexicon.PlayerProfile, PlayerRoleAbilities: lexicon.PlayerRoleAbilities, CastIdentity: lexicon.CastIdentity, Town: TownVillage, Content: lists}).NewCoordinator(Scope{"town", "main"}, 42)
		}
		if err == nil || !strings.Contains(err.Error(), "voice") {
			t.Fatal("accepted a bad voice", bad, err)
		}
	}
}
