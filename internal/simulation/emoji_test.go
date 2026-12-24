// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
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
	for _, list := range []string{"emoji_laugh", "emoji_smile", "emoji_wan", "emoji_cross", "emoji_blush", "emoji_sigh", "emoji_tease", "emoji_fond", "emoji_shrug"} {
		if !b.hasWordList(list) {
			t.Fatal("missing list", list)
		}
		for _, e := range b.wordList(list) { // One a 2016 font shows: a single character, none newer than Unicode 9 (owner: "some are just squares").
			if r := []rune(e); len(r) != 1 || r[0] >= 0x1F900 && r[0] != 0x1F917 && r[0] != 0x1F923 && r[0] != 0x1F937 { // Of the newer block, only 🤗 (Unicode 8), 🤣 and 🤷 (9).
				t.Fatal("an emoji old terminals show as a square:", list, e)
			}
		}
		lists[list] = "|" + strings.Join(b.wordList(list), "|") + "|"
	}
	joke := Exchange{Statement: SpeechLine{Intent: "joke", Topic: "pun"}, Words: "A pun.", Reply: "Ha!"}
	tease := Exchange{Statement: SpeechLine{Intent: teaseIntent, Topic: "tease-rain"}, Words: "Did you swim here?", Reply: "Ha!"}
	plain := Exchange{Statement: SpeechLine{Intent: "personal", Topic: "shake"}, Words: "Shall we shake hands?", Reply: "Gladly."}
	for _, tc := range []struct {
		x    Exchange
		set  func(*SpatialEntity)
		want string
	}{
		{joke, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(listener) }, "emoji_laugh"},
		{plain, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(listener) }, "emoji_smile"},
		{tease, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(listener) }, "emoji_tease"},
		{plain, func(e *SpatialEntity) {
			e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(listener)
			e.Affection = map[string]int{player: fondLevel}
			e.AffectionFade = b.renewed(nil, e.Affection, player, b.affectionStepOf(listener))
		}, "emoji_fond"},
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
		e.Affection, e.AffectionFade = nil, nil // Fond only where a case says so.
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

// Every feeling has text faces beside its emojis, picked with them, and a
// face's bars, braces and backslashes come through whole (owner, 24 December
// 2026).
func TestTextFacesBesideEmojis(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	for _, id := range emojiIDs {
		list := strings.TrimPrefix(id, "words-")
		if !b.hasWordList(list) {
			t.Fatal("missing list", list)
		}
		if feeling, ok := strings.CutPrefix(list, "emoji_"); ok && !b.hasWordList("face_"+feeling) {
			t.Fatal("no text faces for", feeling)
		}
	}
	for _, want := range []string{"¯\\_(ツ)_/¯", "乁| ･ 〰 ･ |ㄏ", "/ᐠ｡ꞈ｡ᐟ\\"} {
		found := false
		for _, list := range []string{"face_shrug", "face_fond"} {
			found = found || slices.Contains(b.wordList(list), want)
		}
		if !found {
			t.Fatalf("%q not kept whole", want)
		}
	}
	if got := Released(b.wordList("face_tease")[slices.IndexFunc(b.wordList("face_tease"), func(w string) bool { return strings.HasSuffix(w, ":‑)") })]); got != "}:‑)" {
		t.Fatalf("a released brace: %q", got)
	}
}
