// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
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
	// Each voice is worded several ways (reply_variants.go), all of them said
	// in time, and read by template since their words are slotted.
	plainIDs := []string{"reply-no-news", "reply-no-news-2", "reply-no-news-3"}
	said := func(id, line string) bool { // A slotted line by template; one with gaps of other kinds as drawn.
		return b.saidAs(id, line) || line == b.lineAt(id, "", nil, wordMoment{person: porter, key: player})
	}
	voiceIDs := func(voice string) []string {
		return []string{"reply-no-news~" + voice, "reply-no-news-2~" + voice, "reply-no-news-3~" + voice}
	}
	// The curt lines are all slotted, so each is read by its template.
	curt := voiceIDs("curt")
	if got := voices(func(e *SpatialEntity) { e.Irritated = 2 }); len(got) != len(curt) || !everySaidAs(said, got, curt) {
		t.Fatal("irritated", got)
	}
	if got := voices(func(e *SpatialEntity) { e.Irritated, e.Outgoing = 0, 9 }); !everySaidAs(said, got, append(plainIDs, voiceIDs("chatty")...)) {
		t.Fatal("outgoing", got)
	}
	if got := voices(func(e *SpatialEntity) { e.Outgoing = 2 }); !everySaidAs(said, got, append(plainIDs, voiceIDs("brief")...)) {
		t.Fatal("introverted", got)
	}
	if got := voices(func(e *SpatialEntity) { e.Outgoing = traitMiddle }); !everySaidAs(said, got, plainIDs) {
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
	// The day after a row, a hello is never warm: curt from someone prickly,
	// stiff from someone warmer, either from someone in between (owner's read
	// of the talk printouts, 24 December 2026). A row too old to make up no
	// longer colours it.
	rowVoices := func(warm int, day int64) map[string]bool {
		withTraits(b, porter, func(e *SpatialEntity) {
			e.Irritated, e.Outgoing, e.Warm = 0, traitMiddle, warm
			e.Rows = map[string]int64{player: day}
		})
		seen := map[string]bool{}
		for tick := range int64(60) {
			words, voice := b.voicedAs("reply-greet-known", b.greetKnownReply(), porter, player, tick)
			if words == "" || strings.Contains(words, "{") {
				t.Fatal("an unfilled reply after a row:", words)
			}
			seen[voice] = true
		}
		return seen
	}
	yesterday := townDay(b.now) - 1
	if got := rowVoices(2, yesterday); len(got) != 1 || !got["curt"] {
		t.Fatal("prickly, after a row:", got)
	}
	if got := rowVoices(9, yesterday); len(got) != 1 || !got["stiff"] {
		t.Fatal("warm, after a row:", got)
	}
	if got := rowVoices(traitMiddle, yesterday); len(got) != 2 || !got["curt"] || !got["stiff"] {
		t.Fatal("in between, after a row:", got)
	}
	if got := rowVoices(9, yesterday-rowDays-1); !got["warm"] || got["stiff"] {
		t.Fatal("a row long past still colours the hello:", got)
	}
	withTraits(b, porter, func(e *SpatialEntity) { e.Rows = nil })
	// Someone who barely likes the player, or doesn't trust them, answers a
	// hello the same way, however outgoing: never "Good, I've been hoping for
	// a bit of company" (owner's read of the cold-shoulder printout).
	saved := b.Entities[porter]
	for _, cool := range []func(e *SpatialEntity){
		func(e *SpatialEntity) { e.Affection = map[string]int{player: 2} },
		func(e *SpatialEntity) { e.Trust = map[string]int{player: -trustedLevel} },
	} {
		withTraits(b, porter, func(e *SpatialEntity) {
			e.Irritated, e.Outgoing, e.Warm = 0, 9, 2
			cool(e)
		})
		for tick := range int64(60) {
			if _, voice := b.voicedAs("reply-greet-known", b.greetKnownReply(), porter, player, tick); voice != "curt" {
				t.Fatal("someone cool toward the player answered", voice)
			}
		}
		b.Entities[porter] = saved
	}
	// Irritated by something else, someone keeps it off a person they're
	// fond of, never "Ah. You." at liking 9, unless they're prickly and at the
	// end of their tether (owner's read of the private-evening printout).
	for _, tc := range []struct {
		warm, irritated int
		curt            bool
	}{{8, 2, false}, {8, maxFeeling, false}, {2, 1, false}, {2, maxFeeling, true}} {
		withTraits(b, porter, func(e *SpatialEntity) {
			e.Irritated, e.IrritatedFade, e.Warm, e.Rows = tc.irritated, 60, tc.warm, nil
			e.Affection = map[string]int{player: fondLevel + 1}
			e.AffectionFade = b.renewed(nil, e.Affection, player, b.affectionStepOf(porter))
		})
		for tick := range int64(30) {
			if _, voice := b.voicedAs("reply-greet-known", b.greetKnownReply(), porter, player, tick); (voice == "curt") != tc.curt {
				t.Fatalf("warm %d, irritated %d, fond of the player: %s", tc.warm, tc.irritated, voice)
			}
		}
		b.Entities[porter] = saved
	}
	// Below even but not low, "fine" comes without the shine, however
	// outgoing and warm: never "Plenty to keep me going!" over a worried face
	// (owner's read of the printouts).
	withTraits(b, porter, func(e *SpatialEntity) {
		e.Irritated, e.Outgoing, e.Warm, e.Rows, e.Mood, e.MoodFade = 0, 9, 8, nil, -1, 60
		e.Affection = map[string]int{player: fondLevel + 1}
		e.AffectionFade = b.renewed(nil, e.Affection, player, b.affectionStepOf(porter))
	})
	if b.feelsLow(b.Entities[porter]) {
		t.Fatal("staged low, not below even")
	}
	for tick := range int64(40) {
		said, voice := b.voicedAs("check-in-fine", b.checkInReply(doingFine), porter, player, tick)
		if voice != "flat" || strings.Contains(said, "!") || strings.Contains(said, "well") {
			t.Fatalf("below even, %s: %q", voice, said)
		}
		if said, voice := b.voicedAs("reply-greet-known", plain, porter, player, tick); voice != "flat" || strings.Contains(said, "Lovely") || strings.Contains(said, "!") {
			t.Fatalf("a hello below even, %s: %q", voice, said)
		}
	}
	b.Entities[porter] = saved
	// A pack that leaves a voice out keeps the plain words.
	delete(b.Phrases, "reply-no-news~curt")
	if got := voices(func(e *SpatialEntity) { e.Irritated = 2 }); !everySaidAs(said, got, plainIDs) {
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

// everySaidAs reports whether each line is one of ids as said, and each id is said.
func everySaidAs(saidAs func(id, line string) bool, lines, ids []string) bool {
	said := map[string]bool{}
	for _, line := range lines {
		i := slices.IndexFunc(ids, func(id string) bool { return saidAs(id, line) })
		if i < 0 {
			return false
		}
		said[ids[i]] = true
	}
	return len(said) == len(ids)
}
