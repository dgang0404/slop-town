// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"cmp"
	"slices"
)

// From talkBreaksVersion a conversation the character took part in, either
// side of it, ends a quiet stretch, though it isn't told as a moment of its
// own. A neighbor checking in, a word with the clerk: the hours around them
// weren't ones where “nothing happened” (found reading the seed-15
// printout after version 232, where check-ins left the morning “quiet”).
const talkBreaksVersion = 233

// From sleepBreaksVersion lying down to sleep ends one too, so an afternoon
// on the street and the night asleep at home aren't one “day … at home”
// (found reading the seed-42 base game's book). And a long stretch whose
// largest part is the night is the night (long_quiet.go), so the hours from
// bedtime to morning don't read “Nothing happened all day at home.” after
// the afternoon already told.
const sleepBreaksVersion = 237

// endsQuiet reports whether an event is a conversation actor was part of,
// or, from sleepBreaksVersion, their lying down to sleep.
func (b *Town) endsQuiet(actor string, e Event) bool {
	if b.ContentVersion >= sleepBreaksVersion && e.Kind == "actor_slept" && e.ActorID == actor {
		return true
	}
	return b.ContentVersion >= talkBreaksVersion && e.Kind == "actors_conversed" &&
		(e.ActorID == actor || e.Payload.Target == actor)
}

// withTalks is the story's moments with each conversation as an untold
// marker, in order, ending with the last tick the character was in the
// story. A marker has no kind and no weight, so it ends a quiet stretch and
// nothing more.
func withTalks(moments []StoryMoment, talks []int64, last int64) []StoryMoment {
	out := slices.Clone(moments)
	for _, t := range talks {
		out = append(out, StoryMoment{Beat: Beat{Tick: t}})
	}
	slices.SortStableFunc(out, func(x, y StoryMoment) int { return cmp.Compare(x.Beat.Tick, y.Beat.Tick) })
	return append(out, StoryMoment{Beat: Beat{Tick: last}})
}
