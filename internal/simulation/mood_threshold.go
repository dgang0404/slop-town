// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// moodThresholdVersion lets where low and good spirits begin differ by person.
// Before it, both begin at 2 for everyone. Nerves move the low line and
// warmth moves the good line, with a small seeded lean. The lines are saved.
const moodThresholdVersion = 138

func (b *Town) seedMoodThresholds() {
	if b.ContentVersion < moodThresholdVersion {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor || e.LowAt != 0 {
			continue
		}
		e.LowAt = b.moodLine(id, "low", e.Nerves >= focusedLevel, e.Nerves > 0 && e.Nerves <= calmLevel)
		e.GoodAt = b.moodLine(id, "good", b.warm(id), b.prickly(id))
		b.Entities[id] = e
	}
}

// moodLine is 1, 2 or 3. sooner begins the feeling at a milder mood. later
// waits until it is stronger. A seeded lean moves the line by one, and it
// stays inside 1 to 3.
func (b *Town) moodLine(id, which string, sooner, later bool) int {
	line := 2
	switch {
	case sooner:
		line = 1
	case later:
		line = 3
	}
	lean := int(seededSample(b.Seed, "mood-line/"+which+"/"+id, 0)%3) - 1
	return min(max(line+lean, 1), 3)
}

func (b *Town) lowLine(e SpatialEntity) int {
	if b.ContentVersion < moodThresholdVersion || e.LowAt == 0 {
		return moodShown
	}
	return e.LowAt
}

func (b *Town) goodLine(e SpatialEntity) int {
	if b.ContentVersion < moodThresholdVersion || e.GoodAt == 0 {
		return moodShown
	}
	return e.GoodAt
}

func (b *Town) feelsLow(e SpatialEntity) bool {
	return b.ContentVersion >= moodVersion && e.Mood <= -b.lowLine(e)
}

func (b *Town) feelsGood(e SpatialEntity) bool {
	return b.ContentVersion >= moodVersion && e.Mood >= b.goodLine(e)
}

func (b *Town) validateMoodLines() error {
	if b.ContentVersion < moodThresholdVersion {
		return nil
	}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		if e.LowAt < 1 || e.LowAt > 3 || e.GoodAt < 1 || e.GoodAt > 3 {
			return fmt.Errorf("invalid spirit lines for %q", id)
		}
	}
	return nil
}

// MoodLinesOf is where this person's low and good spirits begin, for
// developer tools. Both are zero before moodThresholdVersion.
func (b *Town) MoodLinesOf(id string) (low, good int) {
	if b.ContentVersion < moodThresholdVersion {
		return 0, 0
	}
	e := b.Entities[id]
	return e.LowAt, e.GoodAt
}
