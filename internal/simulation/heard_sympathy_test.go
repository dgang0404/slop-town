// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// From version 232 a quiet stretch under a day that crosses into another
// part of the day is named for the part it mostly fills; before, “day”.
func TestQuietStretchMostlyFills(t *testing.T) {
	b := &Town{ContentVersion: heardSympathyVersion, MinuteClock: true}
	at := func(hour, minute int64) int64 { return (hour-7)*60 + minute } // Tick 0 is 7:00.
	if got := b.dayPart(at(8, 7), at(13, 11)); got != QuietMorning {
		t.Fatal("8:07 to 13:11:", got)
	}
	if got := b.dayPart(at(11, 0), at(16, 0)); got != QuietAfternoon {
		t.Fatal("11:00 to 16:00:", got)
	}
	if got := b.dayPart(at(7, 0), at(17, 0)); got != QuietDay {
		t.Fatal("ten hours is a day:", got)
	}
	b.ContentVersion = heardSympathyVersion - 1
	if got := b.dayPart(at(8, 7), at(13, 11)); got != QuietDay {
		t.Fatal("an older town changed:", got)
	}
}

// Sympathy someone overheard is a beat of their story from version 232.
func TestHeardSympathyIsABeat(t *testing.T) {
	b := &Town{ContentVersion: heardSympathyVersion, Notebooks: map[string][]NotebookEntry{
		"town/player": {{SourceSequence: 9, Aside: true, Sympathy: "town/arjun"}},
	}}
	if !b.heardSympathy("town/player", 9) || b.heardSympathy("town/player", 8) || b.heardSympathy("town/ivan", 9) {
		t.Fatal("heard the wrong sympathy")
	}
	if w := beatWeights[BeatSympathyHeard] + firstWeight; w < matteredWeight {
		t.Fatal("the first overheard sympathy isn't told:", w)
	}
}
