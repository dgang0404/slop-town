// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// Mood (docs/plans/stats.md, the proposal the owner approved). It is a running
// balance of recent feelings, from -3 to +3, that moves over days rather than
// minutes:
//   - Being pleased lifts it a step. Being embarrassed, irritated, or worn
//     out by people lowers it a step.
//   - With nothing new, it drifts a step back toward even every half day on
//     town time.
//   - In good spirits (+2 or more), a character is a step readier to speak.
//   - Low (-2 or less), they are a step less ready, and the next slight
//     stings more: embarrassment and irritation last half again as long.
//
// The same rules hold for residents and the player. The player notices their
// own mood: “You're in good spirits.” or “You feel low.”
const (
	maxMood   = 3
	moodShown = 2 // From here, the mood is good spirits or low.
)

func (b *Town) moodStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 12 * 60
	}
	return 12
}

// moodShift is how a mood moves readiness to speak.
func (b *Town) moodShift(e SpatialEntity) int {
	switch {
	case b.feelsGood(e):
		return 1
	case b.feelsLow(e):
		return -1
	}
	return 0
}

// lowStep lengthens an unsettling feeling's step for someone in a low mood.
func (b *Town) lowStep(e SpatialEntity, step int) int {
	if b.feelsLow(e) {
		return step * 3 / 2
	}
	return step
}

// driftMoods lets moods drift back toward even, each at their own pace. It
// runs before the turn's faces are taken, so a mood easing by itself is never
// read as the turn's talk saddening someone: a sad emoji on a friendly "Mm.
// Hello." (owner, 24 December 2026, from the talk printouts).
func (b *Town) driftMoods() map[string]int {
	drift := map[string]int{}
	for id, e := range b.Entities {
		if e.Kind != Actor || e.Mood == 0 {
			continue
		}
		if e.MoodFade--; e.MoodFade <= 0 {
			if e.Mood > 0 {
				e.Mood--
				drift[id] = -1
			} else {
				e.Mood++
				drift[id] = 1
			}
			e.MoodFade = 0
			if e.Mood != 0 {
				e.MoodFade = b.moodStepFor(id, e.Mood) // Each at their own pace (mood_pace.go).
			}
		}
		b.Entities[id] = e
	}
	return drift
}

// advanceMood moves moods by how this turn's feelings changed.
func (b *Town) advanceMood(before *Town) map[string]int {
	tired := map[string]int{} // Dips from tiredness alone: nobody's words did that.
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		was := before.Entities[id]
		shift := 0
		if e.Pleased > was.Pleased {
			shift++
		}
		if e.Embarrassed > was.Embarrassed || e.Irritated > was.Irritated {
			shift--
		}
		wearing := b.wornOut(e) && !b.wornOut(was)
		if wearing {
			shift--
		}
		if shift != 0 {
			shift *= b.moodSwing(id) // Some swing further (mood_pace.go).
			mood := e.Mood
			e.Mood = min(max(e.Mood+shift, -maxMood), maxMood)
			if wearing && shift < 0 && e.Pleased <= was.Pleased && e.Embarrassed <= was.Embarrassed && e.Irritated <= was.Irritated {
				tired[id] = e.Mood - mood
			}
			e.MoodFade = 0
			if e.Mood != 0 {
				e.MoodFade = b.moodStepFor(id, e.Mood)
			}
		}
		b.Entities[id] = e
	}
	return tired
}

// moveMood lifts or lowers a mood for something that isn't a feeling of its
// own, and starts it fading afresh, at that person's own pace.
func (b *Town) moveMood(id string, e *SpatialEntity, by int) {
	was := e.Mood
	if e.Mood = min(max(e.Mood+by, -maxMood), maxMood); e.Mood == was {
		return
	}
	e.MoodFade = 0
	if e.Mood != 0 {
		e.MoodFade = b.moodStepFor(id, e.Mood)
	}
}

// MoodOf is a character's mood, for developer tools.
func (b *Town) MoodOf(id string) int { return b.Entities[id].Mood }

func (b *Town) validMood(id string, e SpatialEntity) error {
	if e.Mood == 0 && e.MoodFade == 0 {
		return nil
	}
	if e.Kind != Actor || e.Mood < -maxMood || e.Mood > maxMood || (e.Mood == 0) != (e.MoodFade == 0) || e.MoodFade < 0 || e.MoodFade > b.mostMoodStep() {
		return fmt.Errorf("invalid mood for %q", id)
	}
	return nil
}
