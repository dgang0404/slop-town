// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Voice (docs/plans/narration-engine.md, step 6). The player's mood and
// nature colour the wording of their story, never its facts. The voice is:
//   - low, in low spirits: sparer, heavier;
//   - bright, in good spirits: warmer, lighter;
//   - otherwise from their nature: blunt for someone prickly, warm for someone
//     warm (trait_effects.go);
//   - plain otherwise, as the player starts in the middle of every trait.
//
// The day's recap is told in the voice the day ended in, kept in the save,
// so a day already told keeps its tone when the mood moves on. The terminal
// holds each voice's words, falling back to the plain ones.
const (
	VoicePlain  = ""
	VoiceLow    = "low"
	VoiceBright = "bright"
	VoiceBlunt  = "blunt"
	VoiceWarm   = "warm"
)

var voices = []string{VoiceLow, VoiceBright, VoiceBlunt, VoiceWarm}

// DayRecap is a day's recap and the voice it's told in.
type DayRecap struct {
	Lines []RecapLine
	Voice string
}

// voiceOf is the voice someone's story is told in now.
func (b *Bakery) voiceOf(id string) string {
	e := b.Entities[id]
	switch {
	case b.ContentVersion >= moodVersion && e.Mood <= -moodShown:
		return VoiceLow
	case b.ContentVersion >= moodVersion && e.Mood >= moodShown:
		return VoiceBright
	case b.prickly(id):
		return VoiceBlunt
	case b.warm(id):
		return VoiceWarm
	}
	return VoicePlain
}

// noteVoice keeps the voice the player's day is in, as the day goes on.
func (b *Bakery) noteVoice(actor string, tick int64) {
	if actor != b.playerID() || !b.recaps() {
		return
	}
	e := b.Entities[actor]
	day, v := townDay(tick), b.voiceOf(actor)
	if e.DayVoices[day] == v {
		return
	}
	e.DayVoices = maps.Clone(e.DayVoices)
	if v == VoicePlain {
		delete(e.DayVoices, day)
	} else {
		if e.DayVoices == nil {
			e.DayVoices = map[int64]string{}
		}
		e.DayVoices[day] = v
	}
	if len(e.DayVoices) == 0 {
		e.DayVoices = nil
	}
	b.Entities[actor] = e
}

func (b *Bakery) validDayVoices(id string, e SpatialEntity) error {
	if e.DayVoices == nil {
		return nil
	}
	if !b.recaps() || id != b.playerID() || len(e.DayVoices) == 0 {
		return fmt.Errorf("invalid voices for %q", id)
	}
	for day, v := range e.DayVoices {
		if day < 1 || !slices.Contains(voices, v) {
			return fmt.Errorf("invalid voice for %q on day %d", id, day)
		}
	}
	return nil
}
