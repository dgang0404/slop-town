// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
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
	for _, list := range []string{"emoji_laugh", "emoji_smile", "emoji_wan", "emoji_cross", "emoji_blush", "emoji_sigh", "emoji_tease", "emoji_fond", "emoji_shrug", "emoji_surprise", "emoji_hug"} {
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
		// A check answered with a stop: no face at all, however they feel.
		{Exchange{Words: "Are you all right?", Reply: "Let's stop.", Delivery: "stop", Statement: SpeechLine{Topic: "check", Intent: closeIntent, Tone: "plain"}},
			func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(listener) }, ""},
		// Asked how they are, and not good: glad to be asked, but no beam.
		{Exchange{Words: "How are you holding up?", Reply: "Not so good, to be honest.", Condition: needsSeat, Statement: checkInQuestion},
			func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, b.pleasedStepFor(listener) }, "emoji_wan"},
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

// Each person keeps a few of each list's emojis as their own, so townsfolk
// emote differently; news surprises, and comfort that lands gets a hug
// (owner, 24 December 2026).
func TestEachPersonHasTheirOwnEmojis(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	people := []string{}
	for _, id := range slices.Sorted(maps.Keys(b.Entities)) {
		if b.Entities[id].Kind == "actor" && len(people) < 12 {
			people = append(people, id)
		}
	}
	kept := map[string]string{}
	for _, list := range []string{"emoji_laugh", "face_laugh", "emoji_sigh"} {
		for _, id := range people {
			own := map[string]bool{}
			for i := range 200 {
				own[b.ownEmoji(id, list, fmt.Sprint("line/", i))] = true
			}
			if len(own) < emojiHabit.least || len(own) > emojiHabit.most {
				t.Fatalf("%s uses %d of %s", id, len(own), list)
			}
			kept[id] += fmt.Sprint(own)
		}
	}
	differ := map[string]bool{}
	for _, v := range kept {
		differ[v] = true
	}
	if len(differ) < len(people)/2 {
		t.Fatal("townsfolk mostly share their emojis", len(differ))
	}
	face0 := face{}
	for _, tc := range []struct {
		x    Exchange
		now  SpatialEntity
		want string
	}{
		{Exchange{Statement: SpeechLine{Intent: confideIntent}}, SpatialEntity{}, "emoji_surprise"},
		{Exchange{Statement: SpeechLine{Intent: rumorIntent}}, SpatialEntity{Pleased: 1}, "emoji_surprise"},
		{Exchange{Statement: SpeechLine{Intent: WarnIntent}, Delivery: "shrugged"}, SpatialEntity{}, "emoji_shrug"},
		{Exchange{Statement: SpeechLine{Intent: confideIntent}}, SpatialEntity{Irritated: 1}, "emoji_cross"},
		{Exchange{Statement: SpeechLine{Intent: consoleIntent}, Consoled: true}, SpatialEntity{}, "emoji_hug"},
		{Exchange{Statement: SpeechLine{Intent: condoleIntent}}, SpatialEntity{Pleased: 1}, "emoji_hug"},
		{Exchange{Statement: SpeechLine{Intent: condoleIntent}}, SpatialEntity{Mood: 1}, "emoji_hug"},
		{Exchange{Statement: SpeechLine{Intent: SecretIntent}}, SpatialEntity{Pleased: 1}, "emoji_surprise"},
	} {
		if got := b.emojiList(tc.x, "someone", face0, tc.now); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.x.Statement.Intent, got, tc.want)
		}
	}
}

// A grown-up pack's own list goes on its warm close-company lines only, and
// the base game, with no such list, keeps to the others (owner, 24 December
// 2026).
func TestAPacksCloseEmojisOnWarmLinesOnly(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	glad := SpatialEntity{Pleased: 1}
	ask := Exchange{Statement: SpeechLine{Topic: "ask", Intent: closeIntent, Tone: "plain"}, Delivery: "yes"}
	if got := b.emojiList(ask, "someone", face{}, glad); got == "emoji_close" {
		t.Fatal("the base game has no close list")
	}
	b.Phrases[wordListPrefix+"emoji_close"] = "😏|😊|😈"
	if got := b.emojiList(ask, "someone", face{}, SpatialEntity{}); got != "emoji_close" {
		t.Fatalf("an ask that got a yes: %q", got)
	}
	for _, d := range []string{"pending", "no"} {
		if got := b.emojiList(Exchange{Statement: ask.Statement, Delivery: d}, "someone", face{}, glad); got == "emoji_close" {
			t.Errorf("an ask, %s, got the close list", d)
		}
	}
	for _, line := range []SpeechLine{
		{Topic: "check", Intent: closeIntent, Tone: "plain"},
		{Topic: "stop", Intent: closeIntent, Tone: "plain"},
		{Topic: "safeword", Intent: closeIntent, Tone: "plain"},
		{Topic: "slow", Intent: closeIntent, Tone: "plain"},
		{Topic: "answer", Intent: closeIntent, Tone: "no"},
		{Topic: "play-no", Intent: closeIntent, Tone: "no"},
	} {
		if got := b.emojiList(Exchange{Statement: line}, "someone", face{}, glad); got == "emoji_close" {
			t.Errorf("%s/%s got the close list", line.Topic, line.Tone)
		}
	}
}
