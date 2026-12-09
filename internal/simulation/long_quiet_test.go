// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// From version 236 a quiet stretch of nine hours to a day that one part
// fills more than half of is named for it; spread across the day, it's a day.
func TestLongQuietStretchMostlyNight(t *testing.T) {
	b := &Town{ContentVersion: longQuietVersion, MinuteClock: true}
	at := func(hour, minute int64) int64 { return (hour-7)*60 + minute } // Tick 0 is 7:00.
	if got := b.dayPart(at(20, 50), at(31, 0)); got != QuietNight {
		t.Fatal("20:50 to 7:00 the next morning:", got)
	}
	if got := b.dayPart(at(7, 20), at(20, 40)); got != QuietDay {
		t.Fatal("7:20 to 20:40 is spread across the day:", got)
	}
	if got := b.dayPart(at(7, 0), at(31, 0)); got != QuietDay {
		t.Fatal("a whole day:", got)
	}
	b.ContentVersion = longQuietVersion - 1
	if got := b.dayPart(at(20, 50), at(31, 0)); got != QuietDay {
		t.Fatal("an older town changed:", got)
	}
}

// From version 237 a long stretch whose largest part is the night is the
// night, even under half of it: from the afternoon, asleep to morning.
func TestBedtimeToMorningIsTheNight(t *testing.T) {
	b := &Town{ContentVersion: sleepBreaksVersion, MinuteClock: true}
	at := func(hour, minute int64) int64 { return (hour-7)*60 + minute }
	if got := b.dayPart(at(15, 6), at(31, 0)); got != QuietNight {
		t.Fatal("15:06 to 7:00 the next morning:", got)
	}
	b.ContentVersion = sleepBreaksVersion - 1
	if got := b.dayPart(at(15, 6), at(31, 0)); got != QuietDay {
		t.Fatal("an older town changed:", got)
	}
}
