// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// shiftList is the hours and what there is to do on a shift, numbered to
// pick from (internal/simulation/shift_list.go).
func shiftList(town *simulation.Town, scene simulation.Scene) string {
	lines := []string{town.MyShift(scene)}
	for i, item := range town.ShiftItems(scene) {
		mark := " "
		if item.Done {
			mark = "✓"
		}
		lines = append(lines, fmt.Sprintf("%s %d. %s", mark, i+1, item.Say))
	}
	if len(lines) > 1 {
		lines = append(lines, "Pick any with “shift 1” and so on, or none. It's all right to leave some.")
	}
	if tips := town.TipsToday(scene); tips != "" {
		lines = append(lines, tips) // simulation/job_tips.go
	}
	lines = append(lines, town.JobDays(scene)...)
	agreed, _ := town.ShiftsAgreed(scene)
	return strings.Join(append(lines, agreed...), "\n")
}

// shiftPick is the command behind a number on that list, or what to say.
func shiftPick(town *simulation.Town, scene simulation.Scene, line string) (command, say string) {
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "shift ")))
	items := town.ShiftItems(scene)
	switch {
	case len(items) == 0:
		return "", town.MyShift(scene)
	case err != nil || n < 1 || n > len(items):
		return "", fmt.Sprintf("Pick a number from 1 to %d. “shift” shows them.", len(items))
	case items[n-1].Done:
		return "", "That one's done."
	case items[n-1].Command == "":
		return "", items[n-1].Say
	}
	return items[n-1].Command, ""
}
