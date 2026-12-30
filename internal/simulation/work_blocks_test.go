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
