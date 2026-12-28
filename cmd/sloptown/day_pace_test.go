// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"testing"
	"time"
)

// A minute lasts as long as the pace says, less whatever the town took over it,
// and somebody stepping in is noticed at once.
func TestThePaceOfADay(t *testing.T) {
	clock := time.Unix(0, 0)
	now := func() time.Time { return clock }
	rest := func(d time.Duration) { clock = clock.Add(d) }
	wants := false
	d := &dayPlan{asked: func() bool { return wants }, speed: daySpeed{minute: time.Second}, minuteFrom: clock}
	for range 3 {
		clock = clock.Add(400 * time.Millisecond) // The town's own work.
		if d.hold(now, rest) {
			t.Fatal("stopped by nobody")
		}
	}
	if clock != time.Unix(3, 0) {
		t.Fatal(clock)
	}
	clock = clock.Add(5 * time.Second) // A slow minute isn't made up for.
	d.hold(now, rest)
	if clock != time.Unix(8, 0) || d.minuteFrom != clock {
		t.Fatal(clock, d.minuteFrom)
	}
	d.told = &blockTold{words: 10} // Ten words said: time to read them, once.
	d.hold(now, rest)
	if clock != time.Unix(11, 0) || d.told.words != 0 {
		t.Fatal(clock, d.told.words)
	}
	d.unpaced = true
	d.hold(now, rest)
	if clock != time.Unix(11, 0) {
		t.Fatal("a night was held back")
	}
	d.unpaced = false
	begun := clock
	wants = true
	if d.on = true; !d.hold(now, rest) || clock != begun || d.on {
		t.Fatal("didn't notice")
	}
	if s, ok := speedNamed("nonsense"); ok || s.name != "steady" {
		t.Fatal(s)
	}
}
