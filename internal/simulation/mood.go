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
	moodVersion = 62
	maxMood     = 3
	moodShown   = 2 // From here, the mood is good spirits or low.
)

func (b *Bakery) moodStep() int {
	if b.MinuteClock && b.ClockRules >= feelingsOnTownTime {
		return 12 * 60
	}
	return 12
}

// moodShift is how a mood moves readiness to speak.
func (b *Bakery) moodShift(e SpatialEntity) int {
	switch {
	case b.ContentVersion < moodVersion:
		return 0
	case e.Mood >= moodShown:
		return 1
	case e.Mood <= -moodShown:
		return -1
	}
	return 0
}

// lowStep lengthens an unsettling feeling's step for someone in a low mood.
func (b *Bakery) lowStep(e SpatialEntity, step int) int {
	if b.ContentVersion >= moodVersion && e.Mood <= -moodShown {
		return step * 3 / 2
	}
	return step
}

// advanceMood lets moods drift, then moves them by how this turn's feelings changed.
func (b *Bakery) advanceMood(before *Bakery) {
	if b.ContentVersion < moodVersion {
		return
	}
	for id, e := range b.Entities {
		if e.Kind != Actor {
			continue
		}
		was := before.Entities[id]
		if e.Mood != 0 {
			if e.MoodFade--; e.MoodFade <= 0 {
				if e.Mood > 0 {
					e.Mood--
				} else {
					e.Mood++
				}
				e.MoodFade = 0
				if e.Mood != 0 {
					e.MoodFade = b.moodStepFor(id, e.Mood) // Each at their own pace (mood_pace.go).
				}
			}
		}
		shift := 0
		if e.Pleased > was.Pleased {
			shift++
		}
		if e.Embarrassed > was.Embarrassed || e.Irritated > was.Irritated {
			shift--
		}
		if b.wornOut(e) && !b.wornOut(was) {
			shift--
		}
		if shift != 0 {
			shift *= b.moodSwing(id) // Some swing further (mood_pace.go).
			e.Mood = min(max(e.Mood+shift, -maxMood), maxMood)
			e.MoodFade = 0
			if e.Mood != 0 {
				e.MoodFade = b.moodStepFor(id, e.Mood)
			}
		}
		b.Entities[id] = e
	}
}

// MoodOf is a character's mood, for developer tools.
func (b *Bakery) MoodOf(id string) int { return b.Entities[id].Mood }

func (b *Bakery) validMood(id string, e SpatialEntity) error {
	if e.Mood == 0 && e.MoodFade == 0 {
		return nil
	}
	if e.Kind != Actor || e.Mood < -maxMood || e.Mood > maxMood || (e.Mood == 0) != (e.MoodFade == 0) || e.MoodFade < 0 || e.MoodFade > b.mostMoodStep() {
		return fmt.Errorf("invalid mood for %q", id)
	}
	return nil
}
