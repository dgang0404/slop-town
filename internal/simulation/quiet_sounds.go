// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"maps"
	"slices"
)

// Listening over time (docs/plans/depth.md, item 8). From quietSoundVersion a
// catalog furnishing can make a quiet sound: a spring settling in a seat,
// flour sifting between a bench's boards. Only someone who stops to listen
// may catch it, from up to two squares away where sound can travel (a closed
// door stops it), with a seeded chance out of 24 equal to their noticing
// (twice their perception). Each listen tries again; listening is perception
// practice, so a careful listener catches more with time. Quiet sounds pass
// and aren't kept. The same rule holds for anyone who listens, and nothing
// about it is shown as a number.
const (
	quietSoundVersion = 200
	quietReach        = 2
)

var quietSoundPhraseIDs = []string{"listen-quiet"}

// quietSounds are the quiet sounds this listener catches at this tick.
func (b *Town) quietSounds(listener string, tick int64) []string {
	if b.ContentVersion < quietSoundVersion {
		return nil
	}
	at := b.Entities[listener].Placement.Cell
	var lines []string
	for _, ref := range slices.Sorted(maps.Keys(b.Entities)) {
		e := b.Entities[ref]
		if e.QuietSound == "" || !b.soundReaches(e.Placement.Cell, at, quietReach) {
			continue
		}
		if int(seededSample(b.Seed, "quiet/"+listener+"/"+ref, uint64(tick))%noticeOutOf) >= b.noticing(listener) {
			continue
		}
		lines = append(lines, b.fillPhrase("listen-quiet", "You catch "+e.QuietSound+".", map[string]string{"sound": e.QuietSound}))
	}
	return lines
}
