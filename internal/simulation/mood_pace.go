// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

// Moods move at each person's pace (docs/plans/depth.md, the feelings audit,
// item 2). The owner: every emotion differs by person, by nature and the
// seed. Before moodPaceVersion every mood drifted back a step every twelve
// hours of town time, and every feeling moved it one step, for everyone.
// From it:
//   - Low spirits linger by nerves: the calm settle a step in half the time,
//     the nervous take half again as long.
//   - Good spirits linger by warmth: warm people keep them longer, prickly
//     people lose them sooner.
//   - Each person has their own seeded lean on top, a fifth either way.
//   - Some people's moods swing: each feeling moves them two steps, not
//     one. Two in five of the nervous, one in ten of those in between, and
//     none of the calm.
//
// The step a mood fades by is drawn when the mood moves, so a mood already
// fading keeps the pace it was given.
const moodPaceVersion = 110

func (b *Bakery) hasMoodPace() bool { return b.ContentVersion >= moodPaceVersion }

// moodStepFor is how long someone's mood takes to drift a step back toward
// even, from the mood it's at now.
func (b *Bakery) moodStepFor(id string, mood int) int {
	step := b.moodStep()
	if !b.hasMoodPace() || mood == 0 {
		return step
	}
	e := b.Entities[id]
	pace := 100
	switch {
	case mood < 0 && e.Nerves >= focusedLevel:
		pace = 150
	case mood < 0 && e.Nerves > 0 && e.Nerves <= calmLevel:
		pace = 50
	case mood > 0 && b.warm(id):
		pace = 130
	case mood > 0 && b.prickly(id):
		pace = 70
	}
	lean := 80 + int(seededSample(b.Seed, "mood-pace/"+id, 0)%41) // 80 to 120 in a hundred.
	return max(step*pace/100*lean/100, 1)
}

// mostMoodStep is the longest a mood step can last, for validation.
func (b *Bakery) mostMoodStep() int {
	if !b.hasMoodPace() {
		return b.moodStep()
	}
	return b.moodStep() * 150 / 100 * 120 / 100
}

// moodSwing is how many steps one feeling moves someone's mood.
func (b *Bakery) moodSwing(id string) int {
	if !b.hasMoodPace() {
		return 1
	}
	e := b.Entities[id]
	in := uint64(10) // In a hundred.
	switch {
	case e.Nerves >= focusedLevel:
		in = 40
	case e.Nerves > 0 && e.Nerves <= calmLevel:
		return 1
	}
	if seededSample(b.Seed, "mood-swing/"+id, 0)%100 < in {
		return 2
	}
	return 1
}

// MoodPaceOf is how long someone's low spirits and good spirits take to drift
// a step, in turns, and how many steps one feeling moves them, for developer
// tools: all zero before moodPaceVersion, when everyone's moods moved alike.
func (b *Bakery) MoodPaceOf(id string) (low, good, swing int) {
	if !b.hasMoodPace() {
		return 0, 0, 0
	}
	return b.moodStepFor(id, -1), b.moodStepFor(id, 1), b.moodSwing(id)
}
