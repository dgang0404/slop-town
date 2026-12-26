// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
)

// The day's weather and light (docs/plans/richer-words.md, step 1). Out of
// doors a character sees the sky: one line, from hand-written fragments
// picked by the seed, for the part of the day, the weather and the street.
// The terminal says it on stepping out and when the hour or the weather
// turns, and look says it again.
//
// The weather is worked out from the seed, the season and the time, so it
// needs no saving. It holds for a seeded two to five hours at a time, drawn
// from what the season makes likely: no snow in summer, frost only on cold
// mornings. Once a day on each street, a line for the season follows.
//
// Weather changes nothing else yet: people don't stay in for rain. Packs can
// add fragments for their own world.

// weatherKinds, by season: how many in twelve each kind comes up.
var weatherKinds = map[string][]struct {
	kind   string
	chance int
}{
	"spring": {{"clear", 4}, {"cloud", 3}, {"rain", 3}, {"wind", 1}, {"fog", 1}},
	"summer": {{"clear", 7}, {"cloud", 2}, {"rain", 2}, {"wind", 1}},
	"autumn": {{"clear", 2}, {"cloud", 3}, {"rain", 3}, {"wind", 2}, {"fog", 2}},
	"winter": {{"clear", 3}, {"cloud", 3}, {"rain", 2}, {"fog", 1}, {"snow", 2}, {"wind", 1}},
}

const (
	weatherLeast, weatherMost = 2, 5 // Hours a spell of weather lasts.
)

// dayParts are the parts of the day, from timeOfDay. One of them, picked by
// the seed for each street and day, brings a line for the season.
var dayParts = []string{"early morning", "morning", "around noon", "afternoon", "evening", "late evening", "night"}

// skyFragment is one hand-written line of light and weather: the parts of
// the day and kinds of weather it fits. Its words are in the word list.
type skyFragment struct {
	id       string
	parts    []string // From timeOfDay.
	weathers []string // Empty for any.
}

var skyFragments = []skyFragment{
	{"sky-lamps-still-on", []string{"early morning"}, []string{"clear", "cloud"}},
	{"sky-first-light", []string{"early morning"}, []string{"clear", "cloud", "wind"}},
	{"sky-mist-low", []string{"early morning", "morning"}, []string{"fog"}},
	{"sky-frost-salt", []string{"early morning"}, []string{"frost"}},
	{"sky-frost-sun", []string{"morning"}, []string{"frost"}},
	{"sky-wet-pavements", []string{"early morning", "morning"}, []string{"rain", "cloud"}},
	{"sky-sun-under-awnings", []string{"morning"}, []string{"clear"}},
	{"sky-rinsed-morning", []string{"morning"}, []string{"clear"}},
	{"sky-wind-with-bite", []string{"morning", "afternoon"}, []string{"wind"}},
	{"sky-drawn-in-pencil", []string{"morning", "around noon", "afternoon"}, []string{"cloud"}},
	{"sky-umbrellas", []string{"morning", "around noon", "afternoon"}, []string{"rain"}},
	{"sky-small-shadows", []string{"around noon"}, []string{"clear"}},
	{"sky-warm-stone", []string{"around noon"}, []string{"clear", "cloud"}},
	{"sky-held-breath", []string{"around noon", "afternoon"}, []string{"cloud"}},
	{"sky-noon-wind", []string{"around noon"}, []string{"wind"}},
	{"sky-noon-fog", []string{"around noon"}, []string{"fog"}},
	{"sky-shower-steams", []string{"around noon", "afternoon"}, []string{"rain"}},
	{"sky-gold-upper-windows", []string{"afternoon"}, []string{"clear"}},
	{"sky-leaves-in-gutter", []string{"afternoon"}, []string{"wind"}},
	{"sky-lights-on-early", []string{"afternoon"}, []string{"cloud", "rain", "fog"}},
	{"sky-thin-sun", []string{"afternoon"}, []string{"clear", "wind"}},
	{"sky-dusk-windows", []string{"evening"}, []string{"clear", "cloud", "wind"}},
	{"sky-weathervane", []string{"evening"}, []string{"clear"}},
	{"sky-chimney-air", []string{"evening", "late evening"}, []string{"clear", "cloud", "frost"}},
	{"sky-rain-halos", []string{"evening", "late evening", "night"}, []string{"rain"}},
	{"sky-television", []string{"late evening", "night"}, []string{"clear", "cloud", "wind"}},
	{"sky-stars", []string{"late evening", "night"}, []string{"clear", "frost"}},
	{"sky-fog-takes-street", []string{"evening", "late evening", "night"}, []string{"fog"}},
	{"sky-cold-night-carries", []string{"night"}, []string{"clear", "frost"}},
	{"sky-snow-falling", []string{"morning", "around noon", "afternoon", "evening"}, []string{"snow"}},
	{"sky-snow-quiet", []string{"early morning", "late evening", "night"}, []string{"snow"}},
	{"sky-first-footsteps", []string{"early morning"}, []string{"clear", "cloud", "wind"}},
	{"sky-early-rain", []string{"early morning"}, []string{"rain"}},
	{"sky-fog-white", []string{"early morning", "morning", "around noon", "afternoon"}, []string{"fog"}},
	{"sky-frost-puddles", []string{"early morning", "morning"}, []string{"frost"}},
	{"sky-shutters", []string{"morning"}, []string{"clear", "cloud", "wind"}},
	{"sky-wind-signs", []string{"early morning", "morning", "around noon", "afternoon", "evening"}, []string{"wind"}},
	{"sky-warm-doorstep", []string{"morning", "around noon", "afternoon"}, []string{"clear"}},
	{"sky-undecided", []string{"morning", "around noon", "afternoon"}, []string{"cloud"}},
	{"sky-rain-gutters", []string{"early morning", "morning", "around noon", "afternoon", "evening"}, []string{"rain"}},
	{"sky-evening-colour", []string{"evening"}, []string{"clear"}},
	{"sky-wind-leans", []string{"evening", "late evening", "night"}, []string{"wind"}},
	{"sky-lit-window", []string{"late evening", "night"}, []string{"clear", "cloud", "wind", "rain", "frost"}},
	{"sky-moon", []string{"late evening", "night"}, []string{"clear", "frost"}},
	{"sky-night-rain", []string{"late evening", "night"}, []string{"rain"}},
	{"sky-fog-lamps", []string{"evening", "late evening", "night"}, []string{"fog"}},
	{"sky-snow-prints", []string{"early morning", "morning", "around noon", "afternoon"}, []string{"snow"}},
	{"sky-snow-light", []string{"evening", "late evening", "night"}, []string{"snow"}},
}

var seasonFragments = map[string][]string{
	"spring": {"sky-spring-confetti", "sky-spring-window-boxes", "sky-spring-boots", "sky-spring-nest", "sky-spring-days"},
	"summer": {"sky-summer-swifts", "sky-summer-soft-tar", "sky-summer-windows", "sky-summer-people", "sky-summer-rose"},
	"autumn": {"sky-autumn-conkers", "sky-autumn-leaves", "sky-autumn-smell", "sky-autumn-geese", "sky-autumn-coats"},
	"winter": {"sky-winter-breath", "sky-winter-workplace-window", "sky-winter-dark", "sky-winter-door", "sky-winter-bird"},
}

func skyPhraseIDs() []string {
	var ids []string
	for _, f := range skyFragments {
		ids = append(ids, f.id)
	}
	for _, season := range []string{"spring", "summer", "autumn", "winter"} {
		ids = append(ids, seasonFragments[season]...)
	}
	return ids
}

// hasSky reports whether this town has weather to see.
func (b *Town) hasSky() bool { return b.MinuteClock }

// weatherAt is the weather at this tick: the spell it falls in, drawn from
// the season. A clear spell before ten on a cold morning is frost.
func (b *Town) weatherAt(tick int64) string {
	day, minute := minuteClockDay(tick)
	season := calendarDay(day).Season
	// Spells run end to end from midnight, each a seeded length.
	start, spell := int64(0), uint64(0)
	for {
		hours := weatherLeast + int64(seededSample(b.Seed, fmt.Sprintf("weather/length/%d", day), spell)%(weatherMost-weatherLeast+1))
		if minute < start+hours*60 {
			break
		}
		start += hours * 60
		spell++
	}
	kinds, total := b.climateWeather(season), 0
	for _, k := range kinds {
		total += k.chance
	}
	pick := int(seededSample(b.Seed, fmt.Sprintf("weather/kind/%d", day), spell) % uint64(total))
	kind := kinds[len(kinds)-1].kind
	for _, k := range kinds {
		if pick < k.chance {
			kind = k.kind
			break
		}
		pick -= k.chance
	}
	if kind == "clear" && minute < 10*60 && (season == "autumn" || season == "winter" || season == "spring" && b.climate() == climateCold) && b.climate() != climateHot {
		return "frost"
	}
	return kind
}

// skyLine is what someone out of doors sees of the sky on this street now,
// or "" indoors or where there's no fragment for it.
func (b *Town) skyLine(at CellPosition, tick int64, observer string) string {
	if !b.hasSky() || !b.inPlace(at, b.StreetID) && b.sideStreetOn(at.FloorID) == nil || b.onTrail(at) { // The street's words are of pavements; the trail's weather comes with hiking (trail.go).
		return ""
	}
	part, weather := b.timeOfDay(tick), b.weatherAt(tick)
	var fits []string
	for _, f := range skyFragments {
		if slices.Contains(f.parts, part) && (len(f.weathers) == 0 || slices.Contains(f.weathers, weather)) {
			fits = append(fits, f.id)
		}
	}
	fits = b.worded(fits)
	if len(fits) == 0 {
		return ""
	}
	day, _ := minuteClockDay(tick)
	street := b.streetNameOn(at)
	key := fmt.Sprintf("sky/%d/%s/%s/%s", day, part, weather, street)
	vars := map[string]string{"street": street}
	m := wordMoment{tick: tick, place: PlaceStreet, person: observer, key: key}
	line := b.lineAt(fits[seededSample(b.Seed, key, 0)%uint64(len(fits))], "", vars, m)
	daily := fmt.Sprintf("sky/season/%d/%s", day, street)
	if seasonal := b.worded(seasonFragments[calendarDay(day).Season]); len(seasonal) > 0 && dayParts[seededSample(b.Seed, daily, 0)%uint64(len(dayParts))] == part {
		line += " " + b.lineAt(seasonal[seededSample(b.Seed, daily, 1)%uint64(len(seasonal))], "", vars, m)
	}
	return line
}

// climateWeather is a season's weather as the town's climate shades it
// (owner, 21 December 2026). Temperate is the season's own; cold brings snow
// through more of the year and more wind, hot more sun and no snow, dry little
// rain or fog, and wet more rain, cloud and fog.
func (b *Town) climateWeather(season string) []struct {
	kind   string
	chance int
} {
	kinds := weatherKinds[season]
	shade := map[string]map[string]int{
		climateCold: {"snow": 3, "wind": 2, "fog": 1},
		climateHot:  {"clear": 6, "snow": -9, "fog": -9, "rain": -1},
		climateDry:  {"clear": 5, "rain": -9, "fog": -9, "wind": 1},
		climateWet:  {"rain": 4, "cloud": 2, "fog": 2},
	}[b.climate()]
	if len(shade) == 0 {
		return kinds
	}
	out := make([]struct {
		kind   string
		chance int
	}, 0, len(kinds)+1)
	seen := map[string]bool{}
	for _, k := range kinds {
		seen[k.kind] = true
		if k.chance += shade[k.kind]; k.chance > 0 {
			out = append(out, k)
		}
	}
	if b.climate() == climateCold && season != "summer" && !seen["snow"] {
		out = append(out, struct {
			kind   string
			chance int
		}{"snow", 2})
	}
	if b.climate() == climateDry && !slices.ContainsFunc(out, func(k struct {
		kind   string
		chance int
	}) bool {
		return k.kind == "rain"
	}) {
		out = append(out, struct {
			kind   string
			chance int
		}{"rain", 1}) // Even a dry town has the odd shower.
	}
	return out
}
