// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// Mood sets the voice first, then nature; the voice each day ended in is
// kept for the player alone, and a day's recap in the journal is told in it.
func TestTheVoiceOfTheStory(t *testing.T) {
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	b := c.bakery
	set := func(mood, warm int) {
		withTraits(b, player, func(e *SpatialEntity) {
			e.Mood, e.Warm, e.MoodFade = mood, warm, 0
			if mood != 0 {
				e.MoodFade = b.moodStep()
			}
		})
	}
	for _, c := range []struct {
		mood, warm int
		want       string
	}{{-moodShown, 8, VoiceLow}, {moodShown, 2, VoiceBright}, {0, 2, VoiceBlunt}, {0, 8, VoiceWarm}, {0, 5, VoicePlain}} {
		set(c.mood, c.warm)
		if got := b.voiceOf(player); got != c.want {
			t.Fatal(c, got)
		}
	}
	set(0, 2)
	b.noteVoice(player, 60)
	if b.Entities[player].DayVoices[1] != VoiceBlunt {
		t.Fatal(b.Entities[player].DayVoices)
	}
	set(0, 5)
	b.noteVoice(player, 120)
	if b.Entities[player].DayVoices != nil {
		t.Fatal("a plain end to the day kept a voice", b.Entities[player].DayVoices)
	}
	set(0, 2)
	b.noteVoice(player, 600)
	b.noteVoice(b.TownsfolkID(1), 600)
	if b.Entities[b.TownsfolkID(1)].DayVoices != nil {
		t.Fatal("someone else's voice was kept")
	}
	if !restores(t, b, c) {
		t.Fatal(b.Validate())
	}
	waitMinutes(t, c, minutesPerDay, "a day")
	entries, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	told := false
	for _, e := range entries {
		if len(e.Recap.Lines) > 0 {
			told = true
			if e.Recap.Voice != c.bakery.Entities[player].DayVoices[1] {
				t.Fatal("day 1 told in", e.Recap.Voice, "not", c.bakery.Entities[player].DayVoices[1])
			}
		}
	}
	if !told {
		t.Fatal("no recap of day 1")
	}
	for name, bad := range map[int64]string{0: VoiceLow, 2: "sing-song"} {
		withTraits(c.bakery, player, func(e *SpatialEntity) { e.DayVoices = map[int64]string{name: bad} })
		if c.bakery.Validate() == nil {
			t.Fatal(name, bad, "was accepted")
		}
	}
	withTraits(c.bakery, player, func(e *SpatialEntity) { e.DayVoices = nil })
	withTraits(c.bakery, guest, func(e *SpatialEntity) { e.DayVoices = map[int64]string{1: VoiceLow} })
	if c.bakery.Validate() == nil {
		t.Fatal("a voice for someone else was accepted")
	}
}
