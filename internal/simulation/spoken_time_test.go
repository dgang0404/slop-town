// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "testing"

// Times are said as people say them, never as the clock shows them (owner,
// 25 December 2026: "At 20:22, I played football with Ignacio Schmidt").
func TestTimesAreSaidAsPeopleSayThem(t *testing.T) {
	b := townWith(t, 42, TownVillage, 0, -1, nil).town
	for minute, want := range map[int64]string{
		20*60 + 22: "about twenty past eight", 18*60 + 30: "half past six", 23*60 + 50: "ten to twelve",
		10*60 + 58: "about eleven o'clock", 12*60 + 15: "quarter past twelve", 21*60 + 44: "about quarter to ten",
	} {
		if got := b.spokenClock(minute); got != want {
			t.Errorf("%d:%02d is said %q, not %q", minute/60, minute%60, got, want)
		}
	}
	b.now = tickAt(3, 15*60)
	for tick, want := range map[int64]string{
		tickAt(3, 15*60-5): "Just now", tickAt(3, 14*60): "A little while ago", tickAt(3, 9*60): "This morning",
		tickAt(3, 13*60): "This afternoon", tickAt(2, 20*60): "Last night", tickAt(2, 8*60): "Yesterday morning",
		tickAt(1, 8*60): "The other day",
	} {
		if got := b.whenAgo(tick); got != want {
			t.Errorf("%d minutes ago is said %q, not %q", b.now-tick, got, want)
		}
	}
	// A meeting promised: "I'll be back here at twenty to three.", not "at 14:40."
	if got := b.hobbyWhen(b.now, tickAt(3, 14*60+40)); got != "twenty to three" {
		t.Error("a meeting's time is said", got)
	}
	if got := b.hobbyWhen(b.now, tickAt(4, 9*60+30)); got != "tomorrow at half past nine" {
		t.Error("tomorrow's meeting is said", got)
	}
}
