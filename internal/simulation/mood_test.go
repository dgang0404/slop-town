// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strings"
	"testing"
)

// cloneWorkplace copies the parts of a town mood reads.
func cloneTown(b *Town) *Town {
	c := *b
	c.Entities = map[string]SpatialEntity{}
	for id, e := range b.Entities {
		c.Entities[id] = e
	}
	return &c
}

// Feelings move the mood: pleased lifts it, embarrassed, irritated or worn
// out lowers it, and with nothing new it drifts back a step at the person's
// own pace. The player is made calm, whose moods never swing two steps.
func TestFeelingsMoveTheMood(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c := fullFeelingsTown(t, 42)
	b := c.town
	withTraits(b, player, func(e *SpatialEntity) { e.Nerves = calmLevel })
	if b.moodSwing(player) != 1 {
		t.Fatal("a calm player's mood swings")
	}
	before := cloneTown(b)
	withTraits(b, player, func(e *SpatialEntity) { e.Pleased, e.PleasedFade = 1, 60 })
	b.driftMoods()
	b.advanceMood(before)
	if p := b.Entities[player]; p.Mood != 1 || p.MoodFade != b.moodStepFor(player, 1) {
		t.Fatal(p.Mood, p.MoodFade, b.moodStepFor(player, 1))
	}
	before = cloneTown(b)
	withTraits(b, player, func(e *SpatialEntity) { e.Pleased = 2 })
	b.driftMoods()
	b.advanceMood(before)
	if b.Entities[player].Mood != 2 {
		t.Fatal(b.Entities[player].Mood)
	}
	scene, _ := c.Scene(player)
	// Pleased, the good spirits read warm (mood_words.go).
	if l, _, ok := b.moodLineFor(scene.Self.MoodWords); scene.Self.Mood != GoodSpirits || !ok || !strings.HasPrefix(l.id, "mood-warm-") || !strings.Contains(scene.Text, scene.Self.MoodWords) {
		t.Fatal(scene.Text)
	}
	for range b.Entities[player].MoodFade - 1 {
		b.driftMoods()
		b.advanceMood(cloneTown(b))
	}
	if b.Entities[player].Mood != 2 {
		t.Fatal("the mood drifted back early", b.Entities[player].Mood)
	}
	b.driftMoods()
	b.advanceMood(cloneTown(b))
	if b.Entities[player].Mood != 1 {
		t.Fatal("the mood didn't drift back in its own time", b.Entities[player].Mood)
	}
	before = cloneTown(b)
	withTraits(b, player, func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, 60 })
	b.driftMoods()
	b.advanceMood(before)
	if b.Entities[player].Mood != 0 || b.Entities[player].MoodFade != 0 {
		t.Fatal("irritation didn't lower the mood", b.Entities[player].Mood)
	}
	before = cloneTown(b)
	withTraits(b, player, func(e *SpatialEntity) {
		e.SocialWear, e.SocialWearFade, e.SocialWornOut = e.EmotionalEndurance, 30, true
	})
	b.driftMoods()
	b.advanceMood(before)
	if b.Entities[player].Mood != -1 {
		t.Fatal("being worn out didn't lower the mood", b.Entities[player].Mood)
	}
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Good spirits make someone a step readier to speak and a low mood a step
// less ready; a low mood also makes slights last half again as long.
func TestMoodMovesReadinessAndSlights(t *testing.T) {
	t.Parallel()
	const guest = "town/guest"
	b := fullFeelingsTown(t, 42).town
	circle := b.tableCircle()
	even := b.readinessIn(guest, circle)
	withTraits(b, guest, func(e *SpatialEntity) { e.Nerves, e.Mood, e.MoodFade = 5, 2, 60 })
	if got := b.readinessIn(guest, circle); got != min(even+1, maxOutgoing) {
		t.Fatal("good spirits", even, got)
	}
	withTraits(b, guest, func(e *SpatialEntity) { e.Mood = -2 })
	if got := b.readinessIn(guest, circle); got != max(even-1, 1) {
		t.Fatal("low", even, got)
	}
	low := b.irritatedStepFor(b.Entities[guest])
	withTraits(b, guest, func(e *SpatialEntity) { e.Mood, e.MoodFade = 0, 0 })
	calm := b.irritatedStepFor(b.Entities[guest])
	if !b.feelsLow(SpatialEntity{Kind: Actor, Mood: -2, LowAt: b.Entities[guest].LowAt}) || low != calm*3/2 {
		t.Fatal("a low mood didn't lengthen irritation", low, calm)
	}
	// Irritation that started while low may outlast the low mood in a save.
	withTraits(b, guest, func(e *SpatialEntity) { e.Irritated, e.IrritatedFade = 1, low })
	if err := b.Validate(); err != nil {
		t.Fatal(err)
	}
}

// A saved mood must be between -3 and +3, with a drift timer while it isn't even.
func TestSavedMoodIsChecked(t *testing.T) {
	t.Parallel()
	for name, damage := range map[string]func(*SpatialEntity){
		"too high": func(e *SpatialEntity) { e.Mood, e.MoodFade = 4, 60 },
		"no timer": func(e *SpatialEntity) { e.Mood = 1 },
		"too long": func(e *SpatialEntity) { e.Mood, e.MoodFade = 1, 12*60*150/100*120/100+1 },
	} {
		b := fullFeelingsTown(t, 42).town
		withTraits(b, "town/guest", damage)
		if b.Validate() == nil {
			t.Fatal("accepted", name)
		}
	}
}
