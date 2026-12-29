// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Paid time off, as the player asks for it (simulation/time_off.go).

func timeOffSays(town *simulation.Town, scene simulation.Scene) string {
	line, booked, free := town.TimeOffNow(scene)
	if len(booked) > 0 {
		line += "\nYou're off: " + strings.Join(booked, ", ") + "."
	}
	if len(free) > 0 {
		line += "\nYou could ask for: " + strings.Join(free, ", ") + ". Type time off " + free[0] + ", or time off 3 days from " + free[0] + "."
	}
	return line
}

func timeOffMenu(town *simulation.Town, scene simulation.Scene) (items []menuChoice) {
	_, booked, free := town.TimeOffNow(scene)
	if len(booked)+len(free) == 0 {
		return nil
	}
	items = append(items, explained("How many days I have left", "time off", "and the days you've got already"))
	for _, day := range free {
		items = append(items, explained("Take "+day+" off", "time off "+day, "on your usual pay"))
	}
	if len(free) > 0 {
		items = append(items, menuChoice{label: "Other days…" + noteMark + "a date, or a few days in a row", value: "time off ", ask: "Which day, such as 14 July, or 3 days from Thursday"})
	}
	for _, day := range booked {
		items = append(items, explained("Work "+day+" after all", "cancel time off "+day, "and keep the day off for later"))
	}
	return items
}
