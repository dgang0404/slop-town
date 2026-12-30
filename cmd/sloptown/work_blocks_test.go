// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"github.com/dgang0404/slop-town/internal/simulation"
	"io"
	"testing"
)

func TestShiftMenuEffort(t *testing.T) {
	d := dayPlan{}
	parts := []simulation.ShiftPart{{Start: 690, End: 750}, {Start: 750, End: 900, Number: 3}}
	menu := d.workMenu(parts)
	if menu.items[0].value != "plan work" {
		t.Fatal(menu)
	}
	for _, line := range []string{menu.items[2].items[2].value, "plan effort 0 easy", "plan effort 1 hard", "plan effort 3 bogus"} {
		d.setEffort(io.Discard, line, parts)
	}
	if d.effort != (simulation.ShiftEffort{"", "", "hard", ""}) || d.so.Effort != d.effort {
		t.Fatal(d.effort)
	}
}
