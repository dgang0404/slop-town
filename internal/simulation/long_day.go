// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// A long day (docs/plans/town-calendar.md, "Night work, and sleep"; owner, 28 December
// 2026: "if you wake up at 5:30am and work at 10pm to 3am you will be more tired than if
// you woke up at 11"). Tiredness goes by the hours since somebody woke. Past the end of
// their usual day they're worse at everything they try, and worse still a few hours on,
// until a whole day awake exhausts them (sleep_length.go). A nap puts it off. Somebody
// with a late shift sleeps in for it. It's the same for the player.
const (
	wornHours = 3 * 60  // Minutes past their usual day until it's worse.
	lateShift = 12 * 60 // A shift that starts from here on is a late one.
)

var (
	usualDay = seededNumber{"awake before it tells", 15*60 + 30, 17*60 + 30}
	sleepsIn = seededNumber{"sleeping in for a late shift", 8 * 60, 9*60 + 30} // The minute of the morning; there's still time for breakfast.
)

var longDayIDs = []string{"long-day", "long-day-worn"}

// longDay is how far past their usual day somebody's been up: 0 for not yet, 1, or 2.
func (b *Town) longDay(id string, e SpatialEntity, tick int64) int {
	if !b.sleepLengthOn() || e.Kind != Actor || e.Dead || e.Asleep || awakeFrom(e) == 0 {
		return 0
	}
	switch over := tick - awakeFrom(e) - int64(b.numberOf(id, usualDay)); {
	case over < 0:
		return 0
	case over < wornHours:
		return 1
	}
	return 2
}

// longDayLine is how it feels, for whoever's having one.
func (b *Town) longDayLine(id string, e SpatialEntity, tick int64) string {
	words := map[string]string{"since": b.spokenClock(b.ClockMinute(e.WokeAt))}
	switch b.longDay(id, e, tick) {
	case 1:
		return b.fillPhrase("long-day", "You've been up since {since}, and it's starting to tell.", words)
	case 2:
		return b.fillPhrase("long-day-worn", "You've been up since {since}, and you're worn right down.", words)
	}
	return ""
}

// lieIn is when somebody with a late shift gets up for it, or 0.
func (b *Town) lieIn(id string, day int64) int64 {
	if _, _, start, _, ok := b.workShiftOf(id); !ok || start < lateShift || b.offWork(id, day) {
		return 0
	}
	return int64(b.numberOf(id, sleepsIn))
}
