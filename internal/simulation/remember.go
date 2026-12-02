// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"fmt"
	"maps"
	"slices"
)

// Memory in the telling (docs/plans/narration-engine.md, step 5). When
// someone the player keeps a memory about (memories.go) comes into view, the
// narrator recalls it in a line: “You remember the day Wren Wickerby brought
// you what you'd asked for.”
//   - Only the player's own kept memories, of things since the story began.
//   - At most once a day for each person (owner decision 3), their strongest
//     memory of that person.
//   - It's narration only. It changes no feeling, and nobody else sees it.
//
// The simulation picks the memory and keeps the day it was recalled; the
// terminal words it from its phrase file. Only in a town with the narrator.

// recallOnMeeting picks the memories the player recalls this turn, on seeing
// the people they're about, and keeps the day each was recalled.
func (b *Bakery) recallOnMeeting(actor string, scene Scene, tick int64) []RecapLine {
	if actor != b.playerID() || !b.recaps() || !b.keepsMemories() {
		return nil
	}
	e := b.Entities[actor]
	kept := slices.Clone(e.Kept)
	slices.SortStableFunc(kept, func(x, y KeptMemory) int { return y.Strength - x.Strength }) // Strongest first.
	day := townDay(tick)
	var lines []RecapLine
	for _, k := range kept {
		if k.About == actor || k.Tick < 0 || e.RecalledDay[k.About] == day {
			continue
		}
		if _, inView := scene.Details[k.About]; !inView {
			continue
		}
		e.RecalledDay = maps.Clone(e.RecalledDay)
		if e.RecalledDay == nil {
			e.RecalledDay = map[string]int64{}
		}
		e.RecalledDay[k.About] = day
		lines = append(lines, RecapLine{Kind: k.Kind, Who: b.called(k.About), Feeling: k.Feeling})
	}
	if lines != nil {
		b.Entities[actor] = e
	}
	return lines
}

func (b *Bakery) validRecalled(id string, e SpatialEntity) error {
	if e.RecalledDay == nil {
		return nil
	}
	if !b.keepsMemories() || e.Kind != Actor || len(e.RecalledDay) == 0 {
		return fmt.Errorf("invalid recalled memories for %q", id)
	}
	for other, day := range e.RecalledDay {
		if other == id || b.Entities[other].Kind != Actor || day < 1 {
			return fmt.Errorf("invalid recalled memory for %q", id)
		}
	}
	return nil
}
