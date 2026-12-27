// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"strconv"
)

// TownDate is the date shared by characters on the same workplace timeline.
// Day counts from one within each season. Year counts from one at world creation.
type TownDate struct {
	Day    int64
	Season string
	Year   int64
}

// townDateAt uses the committed clock or an event's tick. The starting
// instant is day one and the action that reaches tick 24 lands on day two.
func townDateAt(tick int64) TownDate {
	const ticksPerDay = 24
	return calendarDay(tick / ticksPerDay)
}

// calendarDay names the zero-based day count.
const daysPerSeason = 7

var seasons = [...]string{"spring", "summer", "autumn", "winter"}

// Seasons are the year's, in order, and BirthDays the days of one, as a new
// game offers them (birthdays.go).
func Seasons() []string { return slices.Clone(seasons[:]) }

func BirthDays() (days []string) {
	for d := range daysPerSeason {
		days = append(days, strconv.Itoa(d+1))
	}
	return days
}

func calendarDay(day int64) TownDate {
	season := day / daysPerSeason
	const seasonsPerYear = int64(len(seasons))
	return TownDate{
		Day:    day%daysPerSeason + 1,
		Season: seasons[season%seasonsPerYear],
		Year:   season/seasonsPerYear + 1,
	}
}

// On the minute clock one turn is one minute and the town starts at 5:00 on
// day one, so a day holds 1,440 turns. Five is the night's end: nobody wakes
// before it (night.go), and the earliest place opens at six, so on the first
// morning everyone wakes at home and walks to work (varied layouts, piece 1c,
// owner, 17 December 2026).
const (
	minutesPerDay  = 24 * 60
	dayStartMinute = 5 * 60
)

// minuteOfDay and the day count avoid overflow near the end of the clock.
func minuteClockDay(tick int64) (day, minute int64) {
	day, minute = tick/minutesPerDay, tick%minutesPerDay+dayStartMinute
	if minute >= minutesPerDay {
		day, minute = day+1, minute-minutesPerDay
	}
	return day, minute
}

// DayAndMinute is the day of play, from 1, and the minute of that day.
func DayAndMinute(tick int64) (day, minute int64) {
	day, minute = minuteClockDay(tick)
	return day + 1, minute
}

// dateAt gives the date at a tick on this town's clock.
func (b *Town) dateAt(tick int64) TownDate {
	if b == nil || !b.MinuteClock {
		return townDateAt(tick)
	}
	day, _ := minuteClockDay(tick)
	return calendarDay(day)
}

// timeOfDay describes the hour as a character would sense it without a
// clock. It is empty on the 24-turn day, where a turn spans about an hour.
func (b *Town) timeOfDay(tick int64) string {
	if b == nil || !b.MinuteClock {
		return ""
	}
	_, minute := minuteClockDay(tick)
	switch hour := minute / 60; {
	case hour < 5:
		return "night"
	case hour < 8:
		return "early morning"
	case hour < 11:
		return "morning"
	case hour < 13:
		return "around noon"
	case hour < 17:
		return "afternoon"
	case hour < 20:
		return "evening"
	case hour < 23:
		return "late evening"
	}
	return "night"
}

// ClockDay is the town day a tick falls on, from 1, for developer tools, or
// -1 on the 24-turn day.
func (b *Town) ClockDay(tick int64) int64 {
	if b == nil || !b.MinuteClock {
		return -1
	}
	return townDay(tick)
}

// ClockMinute is the exact minute of the day for developer tools, or -1 on the 24-turn day.
func (b *Town) ClockMinute(tick int64) int64 {
	if b == nil || !b.MinuteClock {
		return -1
	}
	_, minute := minuteClockDay(tick)
	return minute
}
