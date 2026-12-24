// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"strings"
	"testing"
)

// A line carries an emoji for how it landed with the listener, from the
// lexicon's lists, and none if it moved nobody (owner, 21 December 2026).
func TestEmojisForHowALineLands(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	var listener string
	for _, id := range b.Residents() {
		if id != player && b.isTownsfolk(id) {
			listener = id
			break
		}
	}
	lists := map[string]string{}
	for _, list := range []string{"emoji_laugh", "emoji_smile", "emoji_wan", "emoji_cross", "emoji_blush", "emoji_sigh"} {
		if !b.hasWordList(list) {
			t.Fatal("missing list", list)
		}
		lists[list] = "|" + strings.Join(b.wordList(list), "|") + "|"
	}
	joke := Exchange{Statement: SpeechLine{Intent: "joke", Topic: "pun"}, Words: "A pun.", Reply: "Ha!"}
	plain := Exchange{Statement: SpeechLine{Intent: "personal", Topic: "shake"}, Words: "Shall we shake hands?", Reply: "Gladly."}
	for _, tc := range []struct {
		x    Exchange
		set  func(*SpatialEntity)
		want string
	}{
		{joke, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(listener) }, "emoji_laugh"},
		{plain, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(listener) }, "emoji_smile"},
		{plain, func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, 30 }, "emoji_cross"},
		{plain, func(e *SpatialEntity) { e.Embarrassed, e.EmbarrassedFade = 1, 30 }, "emoji_blush"},
		{plain, func(e *SpatialEntity) { e.Mood, e.MoodFade = -1, b.moodStepFor(listener, -1) }, "emoji_sigh"},
		{plain, func(e *SpatialEntity) {}, ""},
		// Glad of it on a low day: a wan smile, for a joke too, never a beam or a laugh.
		{plain, func(e *SpatialEntity) {
			e.Pleased, e.PleasedFade, e.Mood, e.MoodFade = 1, b.pleasedStepFor(listener), -maxMood, b.moodStepFor(listener, -maxMood)
		}, "emoji_wan"},
		{joke, func(e *SpatialEntity) {
			e.Pleased, e.PleasedFade, e.Mood, e.MoodFade = 1, b.pleasedStepFor(listener), -maxMood, b.moodStepFor(listener, -maxMood)
		}, "emoji_wan"},
	} {
		c := *b
		c.Entities = maps.Clone(b.Entities)
		e := c.Entities[listener]
		e.Pleased, e.PleasedFade, e.Irritated, e.IrritatedFade, e.Embarrassed, e.EmbarrassedFade, e.Mood, e.MoodFade = 0, 0, 0, 0, 0, 0, 0, 0
		c.Entities[listener] = e
		before := c.faces()
		tc.set(&e)
		c.Entities[listener] = e
		ev := Event{Sequence: 5, Kind: "actors_conversed", ActorID: player, Payload: EventPayload{Target: listener, Dialogue: tc.x}}
		got := c.markEmojis(before, []Event{ev})[0].Payload.Dialogue.Emoji
		if tc.want == "" && got != "" || tc.want != "" && !strings.Contains(lists[tc.want], "|"+got+"|") {
			t.Fatalf("%s: got %q", tc.want, got)
		}
		if msg := withEmoji("They reply, “"+tc.x.Reply+"”", Exchange{Reply: tc.x.Reply, Emoji: got}); got != "" && !strings.HasSuffix(msg, "” "+got) {
			t.Fatal(msg)
		}
	}
}
