// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"math"
	"testing"
)

func TestTownDateBoundaries(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		tick int64
		want TownDate
	}{
		{0, TownDate{1, "April", "spring", 1, "Monday"}},
		{23, TownDate{1, "April", "spring", 1, "Monday"}},
		{24, TownDate{2, "April", "spring", 1, "Tuesday"}},
		{167, TownDate{7, "April", "spring", 1, "Sunday"}},
		{168, TownDate{1, "July", "summer", 1, "Monday"}},
		{336, TownDate{1, "October", "autumn", 1, "Monday"}},
		{671, TownDate{7, "January", "winter", 2, "Sunday"}},
		{672, TownDate{1, "April", "spring", 2, "Monday"}},
		{math.MaxInt64, TownDate{1, "January", "winter", 13725256007224370, "Monday"}},
	} {
		if got := townDateAt(tc.tick); got != tc.want {
			t.Errorf("tick %d: got %+v, want %+v", tc.tick, got, tc.want)
		}
	}
}

func TestACharacterCanMissWholeDays(t *testing.T) {
	t.Parallel()
	const player = "town/player"
	c, err := fullTown(TownSetup{Given: []GivenPerson{{Key: "visitor", At: streetKind(t, TownSetup{}, 42)}}}).NewCoordinator(Scope{"town", "main"}, 42)
	if err != nil {
		t.Fatal(err)
	}
	// Someone else spends the turns; the player acts once, then not again
	// until the next day. What they noticed meanwhile keeps its own dates,
	// and their next page is dated the new day.
	visitor := c.town.GivenID("visitor")
	wait := func(who string, tick int64) {
		t.Helper()
		if r := c.Submit(who, spatialProposal(c, fmt.Sprint(who, tick), ActionWait, ActionArgs{})); r.Status != "accepted" {
			t.Fatal(r)
		}
	}
	wait(player, c.clock.Tick())
	start := c.town.dateAt(c.clock.Tick())
	for c.town.dateAt(c.clock.Tick()) == start {
		wait(visitor, c.clock.Tick())
	}
	scene, err := c.Scene(player)
	if err != nil || scene.Date == start {
		t.Fatal(scene.Date, err)
	}
	before, err := c.Journal(player)
	if err != nil || len(before) == 0 || before[0].Date != start {
		t.Fatalf("journal after another's turns: %v", err)
	}
	wait(player, c.clock.Tick())
	book, err := c.Journal(player)
	if err != nil || len(book) <= len(before) || book[len(book)-1].Date != scene.Date {
		t.Fatalf("journal on return: %+v, %v", book[len(book)-1].Date, err)
	}
}

// A real year has 365 days and the dates everybody knows; a short one has a
// month to each season. Every length comes round to the same day each year,
// whatever season the town starts in.
func TestYearsOfEveryLength(t *testing.T) {
	t.Parallel()
	real := &Town{SeasonDays: RealSeason}
	for day, want := range map[int64]string{0: "Monday 1 March, year 1", 30: "Wednesday 31 March, year 1", 31: "Thursday 1 April, year 1", 135: "Wednesday 14 July, year 1", 305: "Friday 31 December, year 1", 306: "Saturday 1 January, year 2", 364: "Monday 28 February, year 2", 365: "Tuesday 1 March, year 2"} {
		if got := real.calendarDay(day).String(); got != want {
			t.Errorf("day %d is %s, not %s", day, got, want)
		}
	}
	for _, length := range []int{0, 7, 14, 30, RealSeason} {
		for first := range seasons {
			b := &Town{SeasonDays: length, FirstSeason: first, MinuteClock: true}
			if err := b.validYear(); err != nil {
				t.Fatal(err)
			}
			year := b.daysPerYear()
			if length == RealSeason && year != 365 || b.season(0) != seasons[first] || b.calendarDay(0).Day != 1 {
				t.Fatal(length, first, year, b.calendarDay(0))
			}
			seen, last := map[string]bool{}, b.calendarDay(0)
			for day := range 2 * year {
				d := b.calendarDay(day)
				if again := b.calendarDay(day + year); again.DayMonth() != d.DayMonth() || again.Season != d.Season || again.Year != d.Year+1 {
					t.Fatal(length, first, d, "comes round as", again)
				}
				if day < year && seen[d.DayMonth()] {
					t.Fatal(length, first, "twice in a year:", d)
				}
				if seen[d.DayMonth()] = true; d.Season != last.Season && d.Day != 1 || d.Day != last.Day+1 && d.Day != 1 {
					t.Fatal(length, first, last, "then", d)
				}
				if on := b.dayOfYear(d.Month, d.Day); length == RealSeason && on != day%year {
					t.Fatal(length, first, d, "is day", day%year, "not", on)
				}
				if count, gone := b.seasonAt(day); b.seasonNamed(count) != d.Season || gone < 0 || gone >= b.seasonLength((int(count)+first)%len(seasons)) {
					t.Fatal(length, first, d, count, gone)
				}
				last = d
			}
			for _, m := range Months() {
				for _, day := range []int64{1, 14, 31} {
					if on := b.dayOfYear(m, day); on < 0 || on >= year {
						t.Fatal(length, first, m, day, on)
					}
				}
			}
		}
	}
	for _, bad := range []TownSetup{{SeasonDays: 5}, {SeasonDays: 60}, {Starts: "monsoon"}} {
		if (&Town{}).setYear(bad.SeasonDays, bad.Starts) == nil {
			t.Error("allowed", bad.SeasonDays, bad.Starts)
		}
	}
}

// A town with a real year starts when it's asked to, and holds
// together.
func TestATownStartsInAnySeason(t *testing.T) {
	t.Parallel()
	for _, starts := range append(Seasons(), AnySeason) {
		setup := fullTown(TownSetup{SeasonDays: RealSeason, Starts: starts})
		c, err := setup.NewCoordinator(Scope{"town", "main"}, 7)
		if err != nil {
			t.Fatal(starts, err)
		}
		b := c.town
		scene, err := c.Scene(b.playerID())
		if err != nil || starts != AnySeason && scene.Date.Season != starts || scene.Date.Day != 1 {
			t.Fatal(starts, scene.Date, err)
		}
		t.Log(starts, scene.Date, b.Past()[len(b.Past())-1])
		if err := b.Validate(); err != nil {
			t.Fatal(starts, err)
		}
		for i := range 30 {
			if r := c.Submit(b.playerID(), spatialProposal(c, fmt.Sprint(starts, i), ActionWait, ActionArgs{})); r.Status != "accepted" {
				t.Fatal(starts, r)
			}
		}

	}
}
