// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import "fmt"

// ShiftPart uses minutes on the roster clock. Number zero is lunch.
type ShiftPart struct {
	Start, End int64
	Number     int
}

// The owner's ten-hour example has two two-hour blocks, lunch and
// two two-and-a-half-hour blocks. Keep the proportions on other rosters.
func shiftParts(start, end int64, meal bool) (out []ShiftPart) {
	span := end - start
	cuts := [...]int64{start, start + span/4, start + span/2, start + span/2, start + span*3/4, end}
	if meal {
		cuts[1], cuts[2], cuts[3], cuts[4] = start+span/5, start+span*2/5, start+span/2, start+span*3/4
	}
	for i, n := range []int{1, 2, 0, 3, 4} {
		if cuts[i] < cuts[i+1] {
			out = append(out, ShiftPart{cuts[i], cuts[i+1], n})
		}
	}
	return out
}

func (b *Town) shiftPartsFor(id string, start, end int64) []ShiftPart {
	return shiftParts(start, end, b.longShift(id, start, end))
}

// WorkParts shows just the remaining parts, even after stepping away.
func (b Town) WorkParts(scene Scene) (out []ShiftPart) {
	b.now = scene.tick + 1
	start, end, ok := b.blockShift(scene.ObserverID)
	if !ok {
		return nil
	}
	for _, p := range b.shiftPartsFor(scene.ObserverID, start, end) {
		if p.End > b.ClockMinute(b.now) {
			out = append(out, p)
		}
	}
	return out
}

type ShiftEffort [4]string

func (choices ShiftEffort) mode(number int) string {
	if number > 0 && number <= len(choices) {
		if m := choices[number-1]; m == "easy" || m == "hard" {
			return m
		}
	}
	return "auto"
}

// WorkPaces fills only unchosen parts. The roster day and worker, not the
// minute of arrival or the order in which people plan, determine each draw.
func (b Town) WorkPaces(scene Scene, chosen ShiftEffort) ShiftEffort {
	b.now = scene.tick + 1
	for i, pace := range chosen {
		if pace == "" {
			chosen[i] = b.blockPace(scene.ObserverID, i+1)
		}
	}
	return chosen
}

func (b *Town) blockPace(id string, number int) string {
	modes := [...]string{"normal", "easy", "hard"}
	key := fmt.Sprintf("work/pace/%s/%d", id, number)
	return modes[seededSample(b.Seed, key, uint64(townDay(b.now)))%uint64(len(modes))]
}

func (b *Town) leaveForShift(at, door CellPosition, start int64) int64 {
	if h := b.homeAt(at); h != nil {
		at = h.Outside
	} else if z := b.businessAt(at); z != nil {
		at = z.Outside
	}
	return start - int64(b.streetSteps(at, door)) - int64(b.number(blockLinger))
}

// ShiftDue uses the same walking time and margin as an automatic commute.
func (b Town) ShiftDue(scene Scene) (int64, bool) {
	id := scene.ObserverID
	b.now = scene.tick + 1
	start, end, ok := b.blockShift(id)
	if !ok || b.ClockMinute(b.now) >= end {
		return 0, false
	}
	floor, door, _, _, found := b.workShiftOf(id)
	if !found {
		floor, door = b.InteriorID, b.workplaceDoorstep()
	}
	at := b.Entities[id].Placement.Cell
	if at.FloorID == floor && (floor != b.InteriorID || b.inPlace(at, floor)) {
		return start, b.ClockMinute(b.now) >= start-int64(b.number(blockLinger))
	}
	return start, b.ClockMinute(b.now) >= b.leaveForShift(at, door, start)
}
