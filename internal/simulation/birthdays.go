// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"strconv"
)

// Ages and birthdays, the first part (docs/plans/town-calendar.md; owner,
// 27 December 2026: "it should say your name age and birthday and street
// address"). Every grown-up has a birthday on a day of the year and an age,
// from the seed, so neither needs saving, and the age goes up on the day. Who
// remembers whose, growing up and growing old come with the calendar's step,
// and children's ages with them.

// The player can choose their own age and birthday in the new game (owner,
// the same day: "there should always be a choice"), and the seed fills in what
// they leave.

// YoungestAge and OldestAge are the ages a player can ask for.
const YoungestAge, OldestAge = 18, 70

// grownAge is how old a grown-up is when the town's story begins.
var grownAge = seededNumber{"grown age", YoungestAge, OldestAge}

// Birthday is the day, month and season someone was born, with no year, or false for
// a child.
func (b *Town) Birthday(id string) (TownDate, bool) {
	if b.Entities[id].Kind != Actor || b.isChild(id) {
		return TownDate{}, false
	}
	d := b.calendarDay(b.birthdayOn(id))
	d.Year, d.Weekday = 0, ""
	return d, true
}

// birthdayOn is the first day of play that's their birthday, from 0.
func (b *Town) birthdayOn(id string) int64 {
	year := b.daysPerYear()
	born := int64(b.rangeFor("birthday/"+id, 0, int(year)-1))
	if b.selfOf(id) != b.playerID() || b.asked().BornMonth == "" && b.asked().BornDay == "" {
		return born
	}
	seeded := b.calendarDay(born)
	month, day := seeded.Month, seeded.Day
	if asked := b.asked().BornMonth; asked != "" {
		month = capitalize(asked)
	}
	if asked, err := strconv.ParseInt(b.asked().BornDay, 10, 64); err == nil {
		day = asked
	}
	return b.dayOfYear(month, day)
}

// Age is how old a grown-up is at a tick, or 0 for a child.
func (b *Town) Age(id string, tick int64) int {
	if _, ok := b.Birthday(id); !ok {
		return 0
	}
	day := tick / 24
	if b.MinuteClock {
		day, _ = minuteClockDay(tick)
	}
	since := (day - b.birthdayOn(id) + b.daysPerYear()) / b.daysPerYear() // Birthdays there have been since the first day.
	from := b.numberOf(id, grownAge)
	if asked := b.asked().Age; asked != 0 && b.selfOf(id) == b.playerID() {
		from = asked
	}
	if since > 0 && b.birthdayOn(id) == 0 {
		since-- // Born on the town's first day: they're already the age they are.
	}
	return from + int(since)
}

// AboutYou is who the observer is, as they'd fill in a form.
type AboutYou struct {
	Name     string `json:"name"`
	Age      int    `json:"age,omitempty"`
	Birthday string `json:"birthday,omitempty"`
	Today    bool   `json:"today,omitempty"` // It's their birthday.
	Address  string `json:"address,omitempty"`
}

func (b *Town) aboutYou(id string, tick int64) AboutYou {
	you := AboutYou{Name: b.calledName(id), Age: b.Age(id, tick), Address: b.homeAddress(id)}
	if you.Name == "player" { // Nobody's given them a name.
		you.Name = ""
	}
	if d, ok := b.Birthday(id); ok {
		you.Birthday = birthdayWords(d)
		you.Today = b.birthdayToday(id, tick)
	}
	return you
}
