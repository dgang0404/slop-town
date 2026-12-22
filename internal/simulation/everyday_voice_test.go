// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// The player's own words are said as typed, and small-talk replies come in
// the listener's voice.
func TestEverydayWordsAndVoices(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		said     string
		question bool
		want     string
	}{{"hi", false, "Hi."}, {"what's up", true, "What's up?"}, {"good morning", false, "Good morning."}, {"", false, ""}, {"hi; drop table", false, ""}, {"one two three four five", false, ""}} {
		if got := ownWords(tc.said, tc.question); got != tc.want {
			t.Errorf("ownWords(%q) = %q, want %q", tc.said, got, tc.want)
		}
	}
	c := villageAt(t, Easy, 42)
	b := c.town
	porter := "town/" + b.staffPosts()[1].LocalID()
	plain := b.noMemoryReply("news")
	voices := func(setup func(e *SpatialEntity)) []string {
		withTraits(b, porter, setup)
		var seen []string
		for tick := range int64(40) {
			if words := b.voiced("reply-no-news", plain, porter, player, tick); !slices.Contains(seen, words) {
				seen = append(seen, words)
			}
		}
		return seen
	}
	// Each voice is worded several ways (reply_variants.go), all of them said in time.
	wordings := func(voice string) []string {
		if voice == "" {
			ids := []string{"reply-no-news-2", "reply-no-news-3"} // Their word slots filled as said.
			lines := []string{plain}
			for _, id := range ids {
				lines = append(lines, b.lineAt(id, "", nil, wordMoment{person: porter, key: player}))
			}
			return lines
		}
		var lines []string
		for _, id := range []string{"reply-no-news~" + voice, "reply-no-news-2~" + voice, "reply-no-news-3~" + voice} {
			lines = append(lines, b.lineAt(id, "", nil, wordMoment{person: porter, key: player}))
		}
		return lines
	}
	if got := voices(func(e *SpatialEntity) { e.Irritated = 2 }); !slices.Equal(sorted(got), sorted(wordings("curt"))) || !slices.Contains(got, "Nothing. I've been working.") {
		t.Fatal("irritated", got)
	}
	if got := voices(func(e *SpatialEntity) { e.Irritated, e.Outgoing = 0, 9 }); !slices.Equal(sorted(got), sorted(append(wordings(""), wordings("chatty")...))) {
		t.Fatal("outgoing", got)
	}
	if got := voices(func(e *SpatialEntity) { e.Outgoing = 2 }); !slices.Equal(sorted(got), sorted(append(wordings(""), wordings("brief")...))) {
		t.Fatal("introverted", got)
	}
	if got := voices(func(e *SpatialEntity) { e.Outgoing = traitMiddle }); !slices.Equal(sorted(got), sorted(wordings(""))) {
		t.Fatal("in the middle", got)
	}
	for range 10 {
		if !b.likes(porter, player) {
			b.warmTo(porter, player)
		}
	}
	if got := voices(func(e *SpatialEntity) {}); !slices.Contains(got, "Not much, I'm afraid.") {
		t.Fatal("fond", got)
	}
	// A pack that leaves a voice out keeps the plain words.
	delete(b.Phrases, "reply-no-news~curt")
	if got := voices(func(e *SpatialEntity) { e.Irritated = 2 }); !slices.Equal(sorted(got), sorted(wordings(""))) {
		t.Fatal("no curt row", got)
	}
	// Own words are allowed only on a greeting or a news question, and only in a newer town.
	if b.saidAllowed(ActionArgs{Speech: NewsLine, Said: "what's up"}) == "" || b.saidAllowed(ActionArgs{Speech: MindLine, Said: "what's up"}) != "" {
		t.Fatal("own words allowed on the wrong line")
	}

}

func sorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return s
}
