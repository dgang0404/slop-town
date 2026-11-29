// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"math"
	"testing"
)

func TestMinuteClockDaysStartAtSeven(t *testing.T) {
	b := &Bakery{MinuteClock: true}
	for _, tc := range []struct {
		tick      int64
		date      BakeryDate
		minute    int64
		timeOfDay string
	}{
		{0, BakeryDate{1, "spring", 1}, 7 * 60, "early morning"},
		{60, BakeryDate{1, "spring", 1}, 8 * 60, "morning"},
		{4*60 + 30, BakeryDate{1, "spring", 1}, 11*60 + 30, "around noon"},
		{7 * 60, BakeryDate{1, "spring", 1}, 14 * 60, "afternoon"},
		{11 * 60, BakeryDate{1, "spring", 1}, 18 * 60, "evening"},
		{14 * 60, BakeryDate{1, "spring", 1}, 21 * 60, "late evening"},
		{17*60 - 1, BakeryDate{1, "spring", 1}, 24*60 - 1, "night"},
		{17 * 60, BakeryDate{2, "spring", 1}, 0, "night"},
		{22 * 60, BakeryDate{2, "spring", 1}, 5 * 60, "early morning"},
		{17*60 + 5*minutesPerDay, BakeryDate{7, "spring", 1}, 0, "night"},
		{17*60 + 6*minutesPerDay, BakeryDate{1, "summer", 1}, 0, "night"},
	} {
		if got := b.dateAt(tc.tick); got != tc.date {
			t.Fatal(tc.tick, got)
		}
		if got := b.ClockMinute(tc.tick); got != tc.minute {
			t.Fatal(tc.tick, got)
		}
		if got := b.timeOfDay(tc.tick); got != tc.timeOfDay {
			t.Fatal(tc.tick, got)
		}
	}
	// The end of the clock does not overflow.
	if day, minute := minuteClockDay(math.MaxInt64); day <= 0 || minute < 0 || minute >= minutesPerDay {
		t.Fatal(day, minute)
	}
	// The 24-turn day keeps its dates and shows no time of day.
	old := &Bakery{}
	if old.dateAt(24) != (BakeryDate{2, "spring", 1}) || old.timeOfDay(24) != "" || old.ClockMinute(24) != -1 {
		t.Fatal(old.dateAt(24))
	}
}

// A day's worth of turns fits before midnight, and the save keeps the clock.
func TestAMinuteClockTownHoldsADay(t *testing.T) {
	const player = "bakery/player"
	for _, setup := range []BakerySetup{{MinuteClock: true}, {Practice: true, MinuteClock: true}, {SecondTable: true, MinuteClock: true}} {
		c, err := setup.NewCoordinator(Scope{"bakery", "main"}, 42)
		if err != nil {
			t.Fatal(err)
		}
		if !c.bakery.MinuteClock {
			t.Fatal(setup)
		}
		scene, err := c.Scene(player)
		if err != nil || scene.Date != (BakeryDate{1, "spring", 1}) || scene.TimeOfDay != "early morning" {
			t.Fatal(scene.Date, scene.TimeOfDay, err)
		}
		// The 24-turn day would be on day two by now.
		for c.clock.Tick() < 30 {
			if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(r)
			}
		}
		scene, err = c.Scene(player)
		if err != nil || scene.Date != (BakeryDate{1, "spring", 1}) || scene.TimeOfDay != "early morning" {
			t.Fatal(scene.Date, scene.TimeOfDay, err)
		}
		pages, err := c.Journal(player)
		if err != nil {
			t.Fatal(err)
		}
		for _, page := range pages {
			if page.Date != (BakeryDate{1, "spring", 1}) {
				t.Fatal(page.Date)
			}
		}
		data, err := c.bakery.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		restored, err := RestoreBakery(data, "bakery", c.clock)
		if err != nil || !restored.MinuteClock {
			t.Fatal(err)
		}
	}
	// Without the setting a new town keeps the 24-turn day.
	plain, err := (BakerySetup{Practice: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	if plain.bakery.MinuteClock {
		t.Fatal("a plain practice town got the minute clock")
	}
}

// Waiting until after midnight reaches day two and the night.
func TestTheMinuteClockReachesTheNextDay(t *testing.T) {
	const player = "bakery/player"
	c, err := (BakerySetup{MinuteClock: true}).NewCoordinator(Scope{"bakery", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	for c.clock.Tick() < 17*60 {
		if r := c.Submit(player, spatialProposal(c, fmt.Sprint("wait-", c.clock.Tick()), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	scene, err := c.Scene(player)
	if err != nil || scene.Date != (BakeryDate{2, "spring", 1}) || scene.TimeOfDay != "night" {
		t.Fatal(scene.Date, scene.TimeOfDay, err)
	}
}
