// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// How fast a planned day goes by (docs/plans/town-clock.md; the owner, 28
// December 2026: a day in about 10 to 15 minutes). A minute of the town's takes
// at least this long while a block plays, so the map can be watched and there's
// time to step in. It's only how it's shown: nothing in the town knows of it.
// Lines piped in, and a night's sleep, aren't held back.
type daySpeed struct {
	name, says string
	minute     time.Duration
}

var daySpeeds = []daySpeed{
	{"easy", "a day takes about 15 minutes", 900 * time.Millisecond},
	{"steady", "a day takes about 10 minutes", 600 * time.Millisecond},
	{"quick", "a day takes about 5 minutes", 300 * time.Millisecond},
	{"flat out", "as fast as this computer can", 0},
}

const paceWord = "pace"

// lookEvery is how often the player's looked to while a minute passes.
const lookEvery = 30 * time.Millisecond

// speedNamed is a pace by its name, or the steady one.
func speedNamed(name string) (daySpeed, bool) {
	for _, s := range daySpeeds {
		if s.name == name {
			return s, true
		}
	}
	return daySpeeds[1], false
}

func paceWanted() daySpeed {
	var saved struct{ Pace string }
	json.Unmarshal(settingsData(), &saved) // The save's own, over the last used (save_settings.go).
	s, _ := speedNamed(saved.Pace)
	return s
}

// setPace answers “pace”, and “pace quick” and the rest.
func (s townSession) setPace(line string) string {
	if s.day == nil {
		return "There's no day to pace here."
	}
	if name := strings.TrimSpace(strings.TrimPrefix(line, paceWord)); name != "" {
		to, ok := speedNamed(name)
		if !ok {
			return "Choose pace easy, pace steady, pace quick or pace flat out."
		}
		s.day.speed = to
		if err := saveSettings(map[string]any{paceWord: to.name}); err != nil {
			return fmt.Sprintf("A planned day goes by %s: %s. It couldn't be saved for next time: %v.", to.name, to.says, err)
		}
	}
	return fmt.Sprintf("A planned day's pace is %s: %s. The others are pace easy, pace steady, pace quick and pace flat out.", s.day.speed.name, s.day.speed.says)
}

// A minute somebody speaks in lasts as long as it takes to read ("time should
// slow down some times", the owner, 28 December 2026), unless they've asked for
// the day flat out.
const (
	readWord = 200 * time.Millisecond
	readMost = 4 * time.Second
)

func (d *dayPlan) reading() time.Duration {
	if d.told == nil || d.speed.minute == 0 {
		return 0
	}
	return min(readMost, time.Duration(d.told.words)*readWord)
}

// hold lets the rest of a minute go by, looking to the player all the while.
// It's whether they want the day back.
func (d *dayPlan) hold(now func() time.Time, rest func(time.Duration)) bool {
	ends := d.minuteFrom.Add(d.speed.minute + d.reading())
	for {
		if d.asked() {
			d.on = false // What they typed is next.
			return true
		}
		left := ends.Sub(now())
		if d.unpaced || left <= 0 {
			d.minuteFrom = now()
			if d.told != nil {
				d.told.words = 0
			}
			return false
		}
		rest(min(left, lookEvery))
	}
}
