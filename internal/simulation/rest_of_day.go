// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// In a sized town, a long quiet stretch spread across the day that begins
// after something earlier that day isn't “the day”: the player who spent
// the morning at the café and the tailor's, then went home, read “The day
// passed quietly at home.” (found reading the large town's first day). Such
// a stretch is told by the parts of the day it filled, each three hours or
// more, each where they spent most of it: “The afternoon passed quietly at
// home. The evening passed quietly at home.” A stretch from the start of the
// story is still a day, and so is one that runs past midnight, which
// would otherwise leave a piece of it in the next day's look-back.

// quietMoments is a quiet stretch as story moments. after is whether
// something in the story came before it.
func (b *Town) quietMoments(from, to int64, after bool, placeAt func(from, to int64) string) []StoryMoment {
	part := b.dayPart(from, to)
	if !after || part != QuietDay || !b.sized() || !b.MinuteClock || townDay(from) != townDay(to-1) {
		return []StoryMoment{{Quiet: true, From: from, To: to, Part: part, Place: placeAt(from, to)}}
	}
	var out []StoryMoment
	start := from
	for t := from + 1; t <= to; t++ {
		if t < to && b.partOfDay(t) == b.partOfDay(start) {
			continue
		}
		if t-start >= quietGap {
			out = append(out, StoryMoment{Quiet: true, From: start, To: t, Part: b.partOfDay(start), Place: placeAt(start, t)})
		}
		start = t
	}
	return out
}
