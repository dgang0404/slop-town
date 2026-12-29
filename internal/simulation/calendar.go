// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"slices"
	"strconv"
)

// TownDate is the date shared by characters on the same workplace timeline, as
// anybody would say it: Tuesday 14 July, in summer. Year counts from one, and
// goes up on New Year's Day.
type TownDate struct {
	Day     int64 // Of the month.
	Month   string
	Season  string
	Year    int64
	Weekday string
}

// DayMonth is the date with no year: “14 July”.
func (d TownDate) DayMonth() string { return fmt.Sprintf("%d %s", d.Day, d.Month) }

// String is the whole date: “Tuesday 14 July, year 1”.
func (d TownDate) String() string {
	return fmt.Sprintf("%s %s, year %d", d.Weekday, d.DayMonth(), d.Year)
}

// How long a season lasts (docs/plans/town-calendar.md; owner, 14, 16 and 28
// December 2026: chosen in the new game, and a year of 365 days "like
// normal" when nobody chooses). A real season is three real months, so the
// year has twelve of them. In a shorter year each season is one month,
// named for the middle of it: April, July, October and January.
const (
	daysPerSeason = 7  // The shortest, and a town made without a choice, such as a test's.
	longestShort  = 30 // The longest that's still one month to a season.
	RealSeason    = 91 // Three real months: 365 days to the year.
)

var (
	seasons  = [...]string{"spring", "summer", "autumn", "winter"}
	weekdays = [weekLength]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	months   = [...]string{"March", "April", "May", "June", "July", "August", "September", "October", "November", "December", "January", "February"}
	// monthDays are the real months' lengths, from March, the first of spring.
	monthDays = [...]int64{31, 30, 31, 30, 31, 31, 30, 31, 30, 31, 31, 28}
)

const monthsPerSeason = len(months) / len(seasons)

// Seasons are the year's, in order.
func Seasons() []string { return slices.Clone(seasons[:]) }

// Months are the year's as people list them, from January, and BirthDays the
// days of one, as a new game offers them (birthdays.go).
func Months() []string {
	january := slices.Index(months[:], "January")
	return slices.Concat(months[january:], months[:january])
}

func BirthDays() (days []string) {
	for d := range monthDays[0] {
		days = append(days, strconv.FormatInt(d+1, 10))
	}
	return days
}

// AnySeason leaves the season a new town starts in to the seed.
const AnySeason = "any"

// setYear gives a new town its year: how long its seasons are, 0 for the
// shortest, and which it starts in, "" for spring.
func (b *Town) setYear(seasonDays int, starts string) error {
	if seasonDays != 0 && seasonDays != RealSeason && (seasonDays < daysPerSeason || seasonDays > longestShort) {
		return fmt.Errorf("a season can't be %d days long", seasonDays)
	}
	first := 0
	switch starts {
	case "":
	case AnySeason:
		first = b.rangeFor("year/starts", 0, len(seasons)-1)
	default:
		if first = slices.Index(seasons[:], starts); first < 0 {
			return fmt.Errorf("unknown season %q", starts)
		}
	}
	b.SeasonDays, b.FirstSeason = seasonDays, first
	return nil
}

func (b *Town) validYear() error {
	if b.SeasonDays != 0 && b.SeasonDays != RealSeason && (b.SeasonDays < daysPerSeason || b.SeasonDays > longestShort) || b.FirstSeason < 0 || b.FirstSeason >= len(seasons) {
		return fmt.Errorf("invalid year: seasons of %d days from season %d", b.SeasonDays, b.FirstSeason)
	}
	return nil
}

func (b *Town) realYear() bool { return b != nil && b.SeasonDays == RealSeason }

// seasonLength is how many days this one of the four has.
func (b *Town) seasonLength(season int) int64 {
	if b.realYear() {
		n := int64(0)
		for _, days := range monthDays[season*monthsPerSeason : (season+1)*monthsPerSeason] {
			n += days
		}
		return n
	}
	if b == nil || b.SeasonDays == 0 {
		return daysPerSeason
	}
	return int64(b.SeasonDays)
}

// seasonBegins is the day of the year, from 0 on spring's first, that one of
// the four begins.
func (b *Town) seasonBegins(season int) (day int64) {
	for s := range season {
		day += b.seasonLength(s)
	}
	return day
}

func (b *Town) daysPerYear() int64 { return b.seasonBegins(len(seasons)) }

func (b *Town) firstSeason() int {
	if b == nil {
		return 0
	}
	return b.FirstSeason
}

// yearDay is how many springs have begun by a day of play, from 0, the town's
// own first year counting whole, and how far into that year it is.
func (b *Town) yearDay(day int64) (year, into int64) {
	length, begins := b.daysPerYear(), b.seasonBegins(b.firstSeason())
	year, into = day/length, day%length+begins // Added after, so the last day there is doesn't overflow.
	if into >= length {
		year, into = year+1, into-length
	}
	return year, into
}

// seasonAt is the season a day of play is in, counted from the town's first,
// 0, and how many days of it have gone.
func (b *Town) seasonAt(day int64) (count, gone int64) {
	year, into := b.yearDay(day)
	season := 0
	for season < len(seasons)-1 && into >= b.seasonLength(season) {
		into -= b.seasonLength(season)
		season++
	}
	return year*int64(len(seasons)) + int64(season-b.firstSeason()), into
}

// seasonNamed is the name of a season counted from the town's first; before
// that, counting back, is less than 0.
func (b *Town) seasonNamed(count int64) string {
	n := int64(len(seasons))
	return seasons[((count+int64(b.firstSeason()))%n+n)%n]
}

// townDateAt uses the committed clock or an event's tick. The starting
// instant is day one and the action that reaches tick 24 lands on day two.
func townDateAt(tick int64) TownDate {
	const ticksPerDay = 24
	return (*Town)(nil).calendarDay(tick / ticksPerDay)
}

// calendarDay names the zero-based day of play. The town starts on a Monday.
func (b *Town) calendarDay(day int64) TownDate {
	count, gone := b.seasonAt(day)
	year, into := b.yearDay(day)
	d := TownDate{Season: b.seasonNamed(count), Year: year + 1, Weekday: weekdays[day%weekLength]}
	season := slices.Index(seasons[:], d.Season)
	month := season*monthsPerSeason + 1
	if b.realYear() {
		for month = 0; into >= monthDays[month]; month++ {
			into -= monthDays[month]
		}
		gone = into
	}
	d.Day, d.Month = gone+1, months[month]
	if month >= slices.Index(months[:], "January") {
		d.Year++ // Past New Year.
	}
	return d
}

// season is a zero-based day of play's.
func (b *Town) season(day int64) string {
	count, _ := b.seasonAt(day)
	return b.seasonNamed(count)
}

// dayOfYear is the first day of play that falls on a day of a month, or the
// nearest a short year has: its season's month, as far through.
func (b *Town) dayOfYear(month string, day int64) int64 {
	m := slices.Index(months[:], month)
	into := min(day, monthDays[m]) - 1
	season := m / monthsPerSeason
	for _, days := range monthDays[season*monthsPerSeason : m] {
		into += days
	}
	if !b.realYear() {
		whole := (&Town{SeasonDays: RealSeason}).seasonLength(season)
		into = into * b.seasonLength(season) / whole
	}
	year := b.daysPerYear()
	return (b.seasonBegins(season) + into - b.seasonBegins(b.firstSeason()) + year) % year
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
	return b.calendarDay(day)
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
