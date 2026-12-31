// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Keep a way into Building between visits. Reuse the ordinary walking,
// planning and waiting commands, so a choice never moves the clock by itself.
func buildingMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption, work []menuChoice) []menuChoice {
	var visit simulation.BuildingVisit
	if town != nil && town.Builds() {
		visit = town.BuildingVisit(scene)
	}
	var changes, days, actions []menuChoice
	for _, choice := range work {
		if design := visit.Designs[strings.TrimPrefix(choice.value, "council ")]; design != "" {
			choice.label = "Ask for a plot for " + design + noteMark + "the council will decide at a meeting"
		} else if choice.value == "council plan" {
			choice.label = "Review my plans" + noteMark + "check the design and location"
		} else if change, ok := strings.CutPrefix(choice.value, "council plan "); ok {
			choice.label = "Plan — " + change
			changes = append(changes, choice)
			continue
		}
		switch choice.value {
		case "build":
			choice.label = "Build for about an hour"
		case "build all day":
			choice.label = "Build for the day"
		case "build game":
			choice.label = "Play the building game"
		case "build auto":
			choice.label = "Let my character decide"
		case "build day 1", "build day 2", "build day 3":
			choice.label = map[string]string{"build day 1": "Tomorrow", "build day 2": "In two days", "build day 3": "In three days"}[choice.value]
			days = append(days, choice)
			continue
		}
		actions = append(actions, choice)
	}
	work = actions
	if len(days) > 0 {
		work = append(work, opens("Ask neighbours to help", "choose a building day", days))
	}
	if len(changes) > 0 {
		work = append(work, opens("Change the design", "edit your building plan", changes))
	}
	if visit.Hall == "" {
		return work
	}
	var first []menuChoice
	hours := clockText(visit.Opens) + "–" + clockText(visit.Closes)
	switch {
	case visit.Pending:
		label := "Plot requested"
		if visit.Meeting.Weekday != "" {
			label += " — council meets " + visit.Meeting.Weekday + " " + visit.Meeting.DayMonth() + " at " + clockText(visit.Starts)
		}
		first = append(first, explained(label, "how to play free time", "review how building works"))
	case visit.RefusedToday:
		first = append(first, explained("Plot refused — try another day", "how to play free time", "review how building works"))
	case visit.Granted:
		for _, o := range options {
			if o.Action == simulation.ActionGoSpot && o.Args.Body == "plot" {
				first = append(first, explained("Go to my plot", "go to my plot", "walk to your building site"))
			}
			if o.Action == simulation.ActionMoveIn {
				first = append(first, explained("Move in", "move in", "move your household into the finished home"))
			}
		}
	case !visit.Open && visit.OpensAgain && offers(options, simulation.ActionWait):
		first = append(first, explained("Wait for the "+visit.Hall+" to open at "+clockText(visit.Opens), "wait until "+twelveHourTime(clockText(visit.Opens)), "ask for a plot there"))
	case !visit.Inside:
		for _, o := range options {
			if o.Action == simulation.ActionGoInto && o.Args.Target == visit.Hall {
				first = append(first, explained("Visit the "+visit.Hall, actionCommand(o), "ask for a plot · "+hours))
				break
			}
		}
	}
	if len(first)+len(work) == 0 {
		first = append(first, explained("How to build", "how to play free time", "the "+visit.Hall+" · "+hours))
	}
	return append(first, work...)
}
