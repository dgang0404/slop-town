// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strings"
	"testing"
)

// TestWeatherAndLight checks the sky (docs/plans/richer-words.md, step 1)
// over a year of a large town: the weather fits the season (no snow out of
// winter, frost only on cold mornings), it changes through the day, every
// part of the day has a line for every weather it can have, a street's line
// names that street, and indoors there is none.
func TestWeatherAndLight(t *testing.T) {
	t.Parallel()
	b := townWith(t, 42, TownLarge, 0, -1, nil).town
	upAndAbout(t, b)
	street := b.Entities[b.playerID()].Placement.Cell
	if !b.inPlace(street, b.StreetID) {
		t.Fatal("the player doesn't start out of doors")
	}
	b.Climate = climateTemperate // The seasons' own weather; climates are tested below.
	seen, changes := map[string]bool{}, 0
	for day := int64(0); day < 4*7; day++ {
		last := ""
		for minute := int64(0); minute < minutesPerDay; minute += 30 {
			tick := day*minutesPerDay + minute - dayStartMinute
			if tick < 0 {
				continue
			}
			weather, season := b.weatherAt(tick), calendarDay(day).Season
			if weather == "snow" && season != "winter" || weather == "frost" && (minute >= 10*60 || season == "spring" || season == "summer") {
				t.Fatalf("%s on day %d at %d:%02d in %s", weather, day, minute/60, minute%60, season)
			}
			if weather != last && last != "" {
				changes++
			}
			last = weather
			seen[weather] = true
			line := b.skyLine(street, tick, player)
			if line == "" || !strings.Contains(line, b.streetNameOn(street)) || strings.Contains(line, "{") {
				t.Fatalf("no line, or a bad one, for %s %s: %q", b.timeOfDay(tick), weather, line)
			}
		}
	}
	t.Logf("weathers seen in a year: %v; %d changes", seen, changes)
	if len(seen) < 5 || changes < 28 {
		t.Fatal("the weather hardly changes")
	}
	for _, part := range dayParts {
		for _, weather := range []string{"clear", "cloud", "rain", "wind", "fog", "snow"} {
			if !slices.ContainsFunc(skyFragments, func(f skyFragment) bool {
				return slices.Contains(f.parts, part) && slices.Contains(f.weathers, weather)
			}) {
				t.Errorf("no line for %s in %s", weather, part)
			}
		}
	}
	if line := b.skyLine(b.Businesses[0].Entry, 0, player); line != "" {
		t.Fatal("a sky indoors:", line)
	}
}

// Each climate shades the weather (owner, 21 December 2026): cold snows more
// and through more of the year, hot never snows or frosts, dry seldom rains,
// wet rains most.
func TestClimateShadesTheWeather(t *testing.T) {
	t.Parallel()
	b := villageAt(t, Easy, 42).town
	count := map[string]map[string]int{}
	for _, climate := range Climates() {
		b.Climate = climate
		count[climate] = map[string]int{}
		for day := range int64(4 * 28) {
			for hour := range int64(24) {
				count[climate][b.weatherAt(day*minutesPerDay+hour*60)]++
			}
		}
	}
	t.Log(count)
	if count[climateHot]["snow"]+count[climateHot]["frost"] != 0 {
		t.Fatal("snow or frost in a hot town")
	}
	if count[climateCold]["snow"] <= count[climateTemperate]["snow"] {
		t.Fatal("a cold town snows no more than a temperate one")
	}
	if count[climateDry]["rain"] >= count[climateTemperate]["rain"]/3 {
		t.Fatal("a dry town rains too much")
	}
	if count[climateWet]["rain"] <= count[climateTemperate]["rain"] {
		t.Fatal("a wet town rains no more than a temperate one")
	}
}
