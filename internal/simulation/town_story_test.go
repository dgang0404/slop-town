// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

// The town keeps one story of its own, built from town-wide moments as they
// happen and saved with it. A death in a mystery town brings a tragedy in;
// the town's play is the weightiest; and the story restores.
func TestTheTownsStory(t *testing.T) {
	t.Parallel()
	c := townOf(t, 3, TownVillage, 0, nil)
	waitFor(t, c, "plain-", 3*60, func() bool { return false })
	if c.town.TownStory == nil || len(c.town.TownStory.Plays) == 0 {
		t.Fatal("a plain village kept no story")
	}
	for _, p := range c.town.TownStory.Plays {
		if p.Play == "hamlet" || p.Play == "othello" || p.Play == "romeo-and-juliet" {
			t.Fatal("a tragedy in a town without death:", p.Play)
		}
	}
	tragedies := 0
	for seed := range int64(6) {
		c, found := untilFound(t, seed)
		if !found {
			continue
		}
		b := c.town
		i := slices.IndexFunc(b.TownStory.Plays, func(p TownPlay) bool { return p.Play == "hamlet" })
		if i < 0 || b.TownStory.Plays[i].Reached[0] < b.Mystery.FoundTick-1 {
			t.Fatal(seed, "the death didn't start Hamlet when it was found", b.TownStory)
		}
		tragedies++
		play, progress, ok := b.TownPlayNow()
		if !ok {
			t.Fatal(seed, "no play for the town")
		}
		for _, p := range b.TownStory.Plays {
			if p.weight() > progress.weight() {
				t.Fatal(seed, "the town's play isn't the weightiest", play.ID, p.Play)
			}
		}
		if lines := b.TownStoryLines(); len(lines) == 0 {
			t.Fatal(seed, "no lines for developers")
		}
		data, err := b.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		restored, err := RestoreTown(data, "town", c.clock)
		if err != nil {
			t.Fatal(seed, "doesn't restore:", err)
		}
		if len(restored.TownStory.Plays) != len(b.TownStory.Plays) {
			t.Fatal(seed, "the story wasn't saved")
		}
		broken := *b
		broken.TownStory = &TownStory{Plays: []TownPlay{{Play: "no-such-play", Reached: []int64{1}, Kinds: []string{BeatMet}}}}
		if broken.validTownStory() == nil {
			t.Fatal("an unknown play was accepted")
		}
		if tragedies == 2 {
			break
		}
	}
	if tragedies == 0 {
		t.Fatal("no mystery town found its body")
	}
}
