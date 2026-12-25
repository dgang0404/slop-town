// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Times as people say them. Townsfolk telling what they saw say when as
// anyone would, "this afternoon" or "about twenty past eight", not the
// minute on the clock ("At 20:22, I played football"), which is a
// notebook's way of putting it (owner, 25 December 2026, reading round 3).

// spokenClock is a clock time in words, to the nearest five minutes, with
// "about" when it isn't on one: "about twenty past eight", "half past six".
func (b *Town) spokenClock(minute int64) string {
	exact := minute%5 == 0
	m := (minute + 2) / 5 * 5 % (24 * 60)
	hour, past := m/60, m%60
	if past > 30 {
		hour++
	}
	h := numberWord(int(hour % 12))
	switch hour % 12 {
	case 0:
		h = "twelve"
	case 11:
		h = "eleven"
	}
	var said string
	switch past {
	case 0:
		said = h + " o'clock"
	case 15:
		said = "quarter past " + h
	case 30:
		said = "half past " + h
	case 45:
		said = "quarter to " + h
	default:
		if past < 30 {
			said = minuteWords(past) + " past " + h
		} else {
			said = minuteWords(60-past) + " to " + h
		}
	}
	if !exact {
		said = b.phrase("time-about", "about") + " " + said
	}
	return said
}

func minuteWords(n int64) string {
	switch n {
	case 5:
		return "five"
	case 10:
		return "ten"
	case 20:
		return "twenty"
	case 25:
		return "twenty-five"
	}
	return ""
}

// whenAgo is when something happened, said from now, to open a sentence:
// "Just now", "This afternoon", "Last night", "Yesterday morning".
func (b *Town) whenAgo(tick int64) string {
	switch day, today, minute := townDay(tick), townDay(b.now), b.ClockMinute(tick); {
	case b.now-tick < 20:
		return b.phrase("when-just-now", "Just now")
	case b.now-tick < 90:
		return b.phrase("when-while-ago", "A little while ago")
	case day == today && minute < 12*60:
		return b.phrase("when-this-morning", "This morning")
	case day == today && minute < 17*60:
		return b.phrase("when-this-afternoon", "This afternoon")
	case day == today:
		return b.phrase("when-this-evening", "This evening")
	case day == today-1 && minute >= 18*60:
		return b.phrase("when-last-night", "Last night")
	case day == today-1 && minute < 12*60:
		return b.phrase("when-yesterday-morning", "Yesterday morning")
	case day == today-1:
		return b.phrase("when-yesterday-afternoon", "Yesterday afternoon")
	}
	return b.phrase("when-other-day", "The other day")
}

var spokenTimeIDs = []string{"time-about", "when-just-now", "when-while-ago", "when-this-morning", "when-this-afternoon", "when-this-evening", "when-last-night", "when-yesterday-morning", "when-yesterday-afternoon", "when-other-day"}
