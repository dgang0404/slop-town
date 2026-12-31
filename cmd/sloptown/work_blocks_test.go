// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"github.com/dgang0404/slop-town/internal/simulation"
	"io"
	"strings"
	"testing"
)

func TestShiftMenuEffort(t *testing.T) {
	d := dayPlan{}
	parts := []simulation.ShiftPart{{Start: 690, End: 750}, {Start: 750, End: 900, Number: 3}}
	menu := d.workMenu(parts, simulation.ShiftEffort{"normal", "easy", "hard", "normal"})
	if menu.items[0].value != "plan work" || !strings.Contains(menu.items[2].label, "Auto — Work hard") {
		t.Fatal(menu)
	}
	for _, item := range menu.items[2].items {
		if !item.stay {
			t.Fatal("lost shift planner after", item.value)
		}
	}
	for _, line := range []string{menu.items[2].items[2].value, "plan effort 0 easy", "plan effort 1 hard", "plan effort 3 bogus"} {
		d.setEffort(io.Discard, line, parts)
	}
	if d.effort != (simulation.ShiftEffort{"", "", "hard", ""}) || d.so.Effort != d.effort {
		t.Fatal(d.effort)
	}
}

func TestPickOneWorkGame(t *testing.T) {
	d := dayPlan{}
	parts := []simulation.ShiftPart{{Number: 1}, {Number: 2}}
	for _, n := range []int{1, 2} {
		choices := d.workMenu(parts, simulation.ShiftEffort{"normal", "easy", "hard", "normal"}).items[n].items
		d.setGame(io.Discard, choices[len(choices)-1].value, parts)
		if d.gameBlock != n || d.so.GameBlock != n {
			t.Fatal(d.gameBlock)
		}
	}
	d.setGame(io.Discard, "plan game off", parts)
	if d.gameBlock != 0 || d.so.GameBlock != 0 {
		t.Fatal("still selected")
	}
}

func TestShiftInProgressHasOneWayToStepIn(t *testing.T) {
	c, err := measureSetup(7).NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	d := &dayPlan{on: true, blocks: []string{simulation.BlockWork}, effort: simulation.ShiftEffort{"normal"}}
	s := townSession{day: d, liveTown: c.Town, observe: func() (simulation.Scene, error) { return c.Scene("town/player") }}
	menu, _, err := s.menu(townCommand{})
	if err != nil || len(menu) != 1 || menu[0].value != "pause shift" || asMenuItems(menu)[0].ShiftTitle == "" {
		t.Fatal(menu, err)
	}
	d.next(io.Discard)
	if d.playing() || d.effort != (simulation.ShiftEffort{}) {
		t.Fatal("kept a finished shift")
	}
}
