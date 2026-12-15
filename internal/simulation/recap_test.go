// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"testing"
)

// A day's recap tells the quiet stretches and the beats that mattered, the
// six weightiest if there were more, in order, naming who and where as the
// character would; other days and lighter beats stay out.
func TestADaysRecap(t *testing.T) {
	t.Parallel()
	b := townWith(t, 1, TownTown, 0, -1, nil).town
	a, o := unrelated(t, b)
	beat := func(tick int64, kind, with string, weight int) StoryMoment {
		return StoryMoment{Beat: Beat{Tick: tick, Kind: kind, With: with}, Weight: weight, Mattered: weight >= matteredWeight}
	}
	story := []StoryMoment{
		{Quiet: true, From: 0, To: 200, Part: QuietMorning, Place: b.homeOf(player).FloorID},
		beat(210, BeatMet, a, 5),
		beat(220, BeatRumor, o, 4), // Didn't matter.
		beat(230, BeatMet, o, 6),
		beat(240, BeatSlip, o, 9),
		beat(250, BeatLieFound, o, 8),
		beat(260, BeatAccused, o, 7),
		beat(270, BeatLetIn, o, 5),
		beat(280, BeatDeath, a, 6),
		{Quiet: true, From: 300, To: 600, Part: QuietAfternoon, Place: b.StreetID},
		beat(minutesPerDay+10, BeatDeath, a, 8), // Another day.
	}
	withTraits(b, player, func(e *SpatialEntity) { e.Goal = "" })
	lines := b.dayRecap(player, story, 1) // Town days count from 1.
	var kinds []string
	for _, l := range lines {
		kinds = append(kinds, l.Kind)
	}
	// The six weightiest, in order. The two meetings share one place
	// (stacking.go), so the let-in is told too.
	want := []string{RecapQuiet, BeatMet, BeatMet, BeatSlip, BeatLieFound, BeatAccused, BeatLetIn, BeatDeath, RecapQuiet}
	if len(kinds) != len(want) {
		t.Fatal(kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatal(kinds)
		}
	}
	if lines[0].Where != "at home" || lines[0].Part != QuietMorning || lines[8].Where != "on the street" || lines[2].Who != b.Entities[o].Name {
		t.Fatal(lines)
	}
}

// The journal looks back on each day that has ended, as the next begins, in
// a town with a narrator; an older town's journal doesn't.
func TestTheJournalLooksBack(t *testing.T) {
	t.Parallel()
	c := townWith(t, 42, TownVillage, 0, -1, nil)
	waitMinutes(t, c, minutesPerDay+60, "days")
	entries, err := c.Journal(player)
	if err != nil {
		t.Fatal(err)
	}
	recaps := 0
	for i, e := range entries {
		if len(e.Recap.Lines) > 0 {
			recaps++
			if i == 0 || e.Date == entries[i-1].Date {
				t.Fatal("a recap that doesn't open a day", i)
			}
		}
	}
	if recaps != 1 {
		t.Fatal("recaps:", recaps)
	}
	today, err := c.Recap(player)
	if err != nil || len(today.Lines) != 0 {
		t.Fatal("an hour into the day, something to tell:", today, err)
	}

	old := feelingsTown(t, 42)
	waitMinutes(t, old, 30, "old")
	if today, _ := old.Recap(player); today.Lines != nil {
		t.Fatal("an older town recapped", today)
	}
}
