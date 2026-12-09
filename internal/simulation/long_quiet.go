// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// From longQuietVersion a quiet stretch of nine hours up to a day that one
// part of the day fills more than half of is named for that part: a night at
// home after finding a body is “The night passed quietly at home.”, not
// “The day passed quietly at home.” told after the day's events (found
// reading the seed-42 watching printout). Shorter stretches have been named
// for their part since heardSympathyVersion; a stretch spread across the day
// is still a day.
const longQuietVersion = 236

// longStretchPart is the part of the day a long stretch is mostly, or "".
func (b *Town) longStretchPart(from, to int64, part func(int64) string) string {
	if b.ContentVersion < longQuietVersion || to-from >= minutesPerDay {
		return ""
	}
	spent := map[string]int64{}
	for t := from; t < to; t++ {
		spent[part(t)]++
	}
	p := b.mostlyPart(from, to, part)
	if spent[p]*2 > to-from {
		return p
	}
	if p == QuietNight && b.ContentVersion >= sleepBreaksVersion {
		return p // From the afternoon or evening, asleep through to morning: the night (talk_breaks.go).
	}
	return ""
}
