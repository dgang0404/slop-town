// SPDX-License-Identifier: GPL-3.0-or-later
package music

import "slices"

// Singing (docs/plans/sound.md; the owner's answer, 28 December 2026: "humming and la la
// la"). Somebody sings the tune of a piece: its highest line, brought to where their own
// voice lies, one note at a time, with no words.

// Sung is what an instrument's called when it's somebody's voice.
const Sung = "voice"

const (
	quickest = .16 // Seconds between notes: a voice can't go quicker, and leaves some out.
	breath   = 1.4 // Seconds a note is held on for the next one, at most.
)

// The last two digits of a singer's seed are theirs for good.
func sungOn(seed uint64) Instrument {
	if seed%100 < 40 {
		return Hum
	}
	return Voice
}

// middleOf is the middle of somebody's voice: from a low one to a high one.
func middleOf(seed uint64) int32 { return []int32{50, 55, 62, 67, 71}[seed%5] }

// tune is the part of a piece that somebody sings, as notes of the part given.
func tune(notes []Note, h Hand, part int32) (sung []Note) {
	for i := 0; i < len(notes); {
		top := notes[i]
		j := i
		for ; j < len(notes) && notes[j].At == notes[i].At; j++ { // Struck together: the highest.
			if notes[j].Pitch > top.Pitch {
				top = notes[j]
			}
		}
		i = j
		if len(sung) > 0 {
			last := &sung[len(sung)-1]
			if top.Pitch < last.Pitch && top.At < last.At+last.Long || float64(top.At-last.At)*Tick < quickest {
				if top.Pitch <= last.Pitch || float64(top.At-last.At)*Tick < quickest/2 {
					continue // Under the tune, or too quick to sing.
				}
			}
			last.Long = min(last.Long, top.At-last.At)
			if gap := top.At - last.At; float64(gap)*Tick <= breath {
				last.Long = gap // One note runs into the next.
			}
		}
		top.Part = part
		sung = append(sung, top)
	}
	if len(sung) == 0 {
		return nil
	}
	pitches := make([]int32, len(sung))
	for i, n := range sung {
		pitches[i] = n.Pitch
	}
	slices.Sort(pitches)
	middle, theirs, move := pitches[len(pitches)/2], middleOf(h.Seed), int32(0)
	for middle+move > theirs+6 {
		move -= 12
	}
	for middle+move < theirs-6 {
		move += 12
	}
	for i := range sung {
		p := sung[i].Pitch + move
		for p > theirs+14 { // Out of reach: an octave down.
			p -= 12
		}
		for p < theirs-14 {
			p += 12
		}
		sung[i].Pitch, sung[i].Loud = p, max(sung[i].Loud, 70)
	}
	return Slips(sung, h.Slips, h.Seed)
}
