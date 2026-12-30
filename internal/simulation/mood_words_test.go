// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// A shown mood reads as the feeling that drove it, from what the person
// already feels, and the same mood is worded differently day to day and
// person to person (mood_words.go).
func TestMoodsAreWordedByWhereTheyComeFrom(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	const player = "town/player"
	set := func(change func(e *SpatialEntity)) string {
		withTraits(b, player, func(e *SpatialEntity) {
			e.Mood, e.MoodFade, e.Embarrassed, e.Irritated, e.Pleased, e.ReliefTurns, e.NeedFelt = 0, 0, 0, 0, 0, 0, ""
			e.SocialWear, e.Nerves = 0, 5
			change(e)
		})
		return b.moodState(player)
	}
	for _, tc := range []struct {
		want   string
		change func(e *SpatialEntity)
	}{
		{"", func(e *SpatialEntity) { e.Mood = -1 }},
		{"ashamed", func(e *SpatialEntity) { e.Mood, e.Embarrassed = -2, 1 }},
		{"frustrated", func(e *SpatialEntity) { e.Mood, e.Irritated = -2, 1 }},
		{"weary", func(e *SpatialEntity) { e.Mood, e.SocialWear = -2, e.EmotionalEndurance }},
		{"lonely", func(e *SpatialEntity) { e.Mood, e.NeedFelt = -2, WantCompany }},
		{"anxious", func(e *SpatialEntity) { e.Mood, e.Nerves = -2, moodAnxiousAt }},
		{"warm", func(e *SpatialEntity) { e.Mood, e.Pleased = 2, 1 }},
		{"at-ease", func(e *SpatialEntity) { e.Mood, e.ReliefTurns = 2, 1 }},
		{"buoyant", func(e *SpatialEntity) { e.Mood = 3 }},
	} {
		if got := set(tc.change); got != tc.want && !(tc.want == "buoyant" && got == "cheerful") {
			t.Errorf("want %q, got %q", tc.want, got)
		}
	}
	if got := set(func(e *SpatialEntity) { e.Mood = -2 }); got != "sad" && got != "flat" {
		t.Errorf("a low with no cause read %q", got)
	}

	// Day to day, the line never repeats, and over a month more than one shows.
	set(func(e *SpatialEntity) { e.Mood, e.Embarrassed = -2, 1 })
	seen := map[string]bool{}
	last := ""
	for day := int64(0); day < 30; day++ {
		l, ok := b.moodWords(player, day*minutesPerDay)
		if !ok || l.id == last || !strings.HasPrefix(l.id, "mood-ashamed-") || l.deep {
			t.Fatalf("day %d: %+v after %q", day, l, last)
		}
		last, seen[l.id] = l.id, true
	}
	if len(seen) < 2 {
		t.Fatal("the same words every day", seen)
	}

	// Nature leans the lines: no soft words for the prickly, no blunt for the warm.
	for _, warm := range []int{1, 9} {
		for state, lines := range moodLines {
			for _, deep := range []bool{false, true} {
				for _, l := range b.moodFits(lines, deep, warm) {
					if (warm == 1 && l.tone == "soft" && hasTone(lines, deep, "")) || (warm == 9 && l.tone == "blunt" && hasTone(lines, deep, "")) {
						t.Errorf("%s at warmth %d got %s", state, warm, l.id)
					}
				}
			}
		}
	}

	// The scene shows the words, and the journal puts them in the first person.
	set(func(e *SpatialEntity) { e.Mood, e.Embarrassed = -3, 1 })
	scene, err := c.Scene(player)
	if err != nil || scene.Self.Mood != FeelingLow || !strings.Contains(scene.Text, scene.Self.MoodWords) {
		t.Fatal(scene.Self, err)
	}
	l, kind, ok := b.moodLineFor(scene.Self.MoodWords)
	if !ok || kind != FeelingLow || !l.deep {
		t.Fatal("the scene's mood words aren't a deep line", scene.Self.MoodWords)
	}
	if o := b.personalObservation(scene.Self.MoodWords); o.Kind != FeelingLow {
		t.Fatal(o)
	}
	if got := JournalObservationPhrase(b, FeelingLow, scene.Self.MoodWords); func() bool { want, _ := b.moodRemembered(scene.Self.MoodWords); return got != want }() || !strings.Contains(got, "I") {
		t.Fatal(got)
	}
}

// Every line in every bucket is in the catalog, in both forms.
func TestEveryMoodLineIsInTheCatalog(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for _, id := range moodPhraseIDs() {
		if b.Phrases[id] == "" {
			t.Error("missing", id)
		}
	}
	for state, lines := range moodLines {
		for _, l := range lines {
			if b.Phrases[l.id] != l.you || b.Phrases["journal-"+l.id] != l.me {
				t.Errorf("%s: the catalog's %s differs from its fallback", state, l.id)
			}
		}
	}
}

func hasTone(lines []moodLine, deep bool, tone string) bool {
	for _, l := range lines {
		if l.deep == deep && l.tone == tone {
			return true
		}
	}
	return false
}

// A mood line's scene and journal words hold the same slots, so the journal
// can remember the words the scene used; and a filled line is still known.
func TestMoodLinesKeepTheirWords(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	varied := 0
	for state, lines := range moodLines {
		for _, l := range lines {
			if !slices.Equal(slotNames(l.you), slotNames(l.me)) {
				t.Errorf("%s: %s and its journal words hold different slots", state, l.id)
			}
			seen := map[string]bool{}
			for _, who := range []string{"town/a", "town/b", "town/c", "town/d", "town/e", "town/f"} {
				said := b.moodSentence(l, who)
				seen[said] = true
				if strings.Contains(said, "{") {
					t.Errorf("%s: unfilled %q", l.id, said)
				}
				got, _, words, ok := b.moodLineSaid(said)
				if !ok || got.id != l.id {
					t.Errorf("%q isn't known as %s", said, l.id)
					continue
				}
				if remembered, _ := b.moodRemembered(said); len(words) > 0 && !strings.Contains(remembered, words[0]) {
					t.Errorf("%q remembered as %q", said, remembered)
				}
			}
			if len(seen) > 1 {
				varied++
			}
		}
	}
	if varied < 20 {
		t.Error("only", varied, "mood lines vary from person to person")
	}
}

// Every way a mood line can be filled is known as that line and no other.
func TestEveryFilledMoodLineIsKnown(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	for _, lines := range moodLines {
		for _, l := range lines {
			fills := []string{b.Phrases[l.id]}
			for _, name := range slotNames(b.Phrases[l.id]) {
				var next []string
				for _, f := range fills {
					for _, w := range b.wordList(name) {
						next = append(next, strings.Replace(f, "{~"+name+"}", w, 1))
					}
				}
				fills = next
			}
			for _, said := range fills {
				if got, _, _, ok := b.moodLineSaid(said); !ok || got.id != l.id {
					t.Errorf("%q is known as %q, not %s", said, got.id, l.id)
				}
			}
		}
	}
}

// Others show a shown mood by what can be seen, worded by where it comes
// from; some keep it in, and a fresh face comes first (mood_words.go).
func TestOthersShowTheirMoods(t *testing.T) {
	t.Parallel()
	c := villageAt(t, Easy, 42)
	b := c.town
	upAndAbout(t, b)
	const player = "town/player"
	shown, hidden := 0, 0
	for id, e := range b.Entities {
		if e.Kind != Actor || id == player || e.Dead {
			continue
		}
		withTraits(b, id, func(e *SpatialEntity) {
			e.Mood, e.MoodFade, e.Embarrassed, e.Irritated, e.Pleased, e.ReliefTurns, e.NeedFelt, e.SocialWear = -2, 60, 0, 0, 0, 0, "", 0
		})
		look := b.moodLookOf(id, b.now)
		if look == "" {
			hidden++
			continue
		}
		shown++
		if !strings.Contains(look, e.Name) || strings.Contains(look, "{") || strings.Contains(look, "the "+e.Name) {
			t.Error(id, look)
		}
		for _, word := range []string{"sad", "ashamed", "lonely", "flat", "anxious", "weary"} {
			if strings.Contains(look, " "+word+".") {
				t.Error("a look names the feeling:", look)
			}
		}
	}
	if shown == 0 || hidden == 0 {
		t.Fatalf("shown %d, kept in %d: everyone should neither show nor hide", shown, hidden)
	}
	// In the scene, a look shows only where nothing fresher does.
	for id, e := range b.Entities {
		if e.Kind != Actor || id == player || b.moodLookOf(id, b.now) == "" {
			continue
		}
		moveTo(b, player, e.Placement)
		scene, err := c.Scene(player)
		if err != nil || scene.Details[id].MoodLook != b.moodLookOf(id, b.now) || scene.Details[id].Mood != FeelingLow || (!strings.Contains(scene.Text, scene.Details[id].MoodLook) && !strings.Contains(scene.Text, b.AfterName(id, scene.Details[id].MoodLook))) {
			t.Fatal(id, scene.Details[id], err)
		}
		withTraits(b, id, func(e *SpatialEntity) { e.Embarrassed = 1 })
		if scene, _ = c.Scene(player); scene.Details[id].MoodLook != "" || scene.Details[id].Expression == "" && b.visibleFaceKind(id, b.Entities[id]) != "" {
			t.Fatal("the mood came before the fresh face", scene.Details[id])
		}
		break
	}
	for _, id := range moodLookIDs() {
		if b.Phrases[id] == "" {
			t.Error("missing", id)
		}
	}
}
