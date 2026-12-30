// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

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
