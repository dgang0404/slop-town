// SPDX-License-Identifier: GPL-3.0-or-later
package simulation

import (
	"slices"
	"testing"
)

func TestWorkBlockHours(t *testing.T) {
	want := []ShiftPart{{450, 570, 1}, {570, 690, 2}, {690, 750, 0}, {750, 900, 3}, {900, 1050, 4}}
	if got := shiftParts(450, 1050, true); !slices.Equal(got, want) {
		t.Fatal(got)
	}
	for _, meal := range []bool{true, false} {
		for span := int64(1); span <= 1440; span++ {
			cursor := int64(300)
			for _, p := range shiftParts(cursor, cursor+span, meal) {
				if p.Start != cursor || p.End <= cursor || !meal && p.Number == 0 {
					t.Fatal(span, p)
				}
				cursor = p.End
			}
			if cursor != 300+span {
				t.Fatal(span, cursor)
			}
		}
	}
}

func TestDailyWorkGameRotation(t *testing.T) {
	c := townWith(t, 7, TownLarge, 0, -1, nil)
	b := c.town
	for round := 0; round < 3; round++ {
		seen := map[string]bool{}
		for range jobGameKinds {
			e := b.Entities[player]
			kind := b.dailyWorkGame(player, e.Attendance)
			if seen[kind] || !slices.Contains(jobGameKinds, kind) {
				t.Fatal(round, kind)
			}
			seen[kind] = true
			b.playedAtWork(&e)
			e.Attendance = e.Attendance.newJob()
			if !e.Attendance.playedToday(b.now) || e.Attendance.playedToday(b.now+minutesPerDay) {
				t.Fatal(e.Attendance)
			}
			b.Entities[player] = e
		}
	}
	data, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	back, err := RestoreTown(data, b.WorldID, c.clock)
	if err != nil {
		t.Fatal(err)
	}
	if back.Entities[player].Attendance != b.Entities[player].Attendance {
		t.Fatal("lost game history")
	}
}
