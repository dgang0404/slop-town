// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"strconv"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

type menuChoice struct{ label, value string }
type menuSource func() ([]menuChoice, *simulation.Scene, error)
type readMenuLine func(menuSource, bool, <-chan time.Time) (string, *simulation.Scene, error)

func (s townSession) menu(cmd townCommand) ([]menuChoice, *simulation.Scene, error) {
	var choices []menuChoice
	leads := menuChoice{leadsCommand, leadsCommand}
	if question := cmd.question(); question != nil {
		for i, option := range question.options {
			n := strconv.Itoa(i + 1)
			choices = append(choices, menuChoice{n + ". " + option.label, n})
		}
		if question == &cmd.speech && question.repeatNumber == 0 {
			choices = append(choices, leads)
		}
		return append(choices, menuChoice{"cancel", "cancel"}), nil, nil
	}
	scene, err := s.observe()
	if err != nil {
		return nil, nil, err
	}
	options, err := s.available()
	if err != nil {
		return nil, nil, err
	}
	var directions []menuChoice
	for _, option := range options {
		if option.Action != simulation.ActionPost && option.Action != simulation.ActionCall && option.Args.Target != "" && len(scene.MatchingTargets(option.Args.Target)) == 0 ||
			option.Args.Container != "" && len(scene.MatchingTargets(option.Args.Container)) == 0 {
			continue
		}
		command := workplaceCommand(actionCommand(option), scene.Workplace)
		choice := menuChoice{command, command}
		if option.Action == simulation.ActionMove {
			directions = append(directions, choice)
		} else {
			choices = append(choices, choice)
		}
	}
	choices = append(choices, directions...)
	choices = append(choices, menuChoice{"look", "look"}, menuChoice{"calendar", "calendar"}, menuChoice{"journal", "journal"},
		menuChoice{peopleCommand, peopleCommand}, menuChoice{"journal accounts", "journal accounts"}, leads, menuChoice{firstSightingsCommand, firstSightingsCommand}, menuChoice{lastSightingsCommand, lastSightingsCommand},
		menuChoice{"export journal", "export journal"}, menuChoice{"export illustrated journal", "export illustrated journal"})
	setting := "narration story"
	if s.narrator.style == "story" {
		setting = "narration brief"
	}
	choices = append(choices, menuChoice{setting, setting}, menuChoice{"quit", "quit"})
	for i := range choices {
		choices[i].label = noted(choices[i].label, scene.Difficulty, scene.WorkBench) // Only the label: choosing sends the bare command.
	}
	return choices, &scene, nil
}

// menuItems is the menu as the page's terminal box offers it.
func menuItems(menu menuSource) []view.MenuItem {
	if menu == nil {
		return nil
	}
	choices, _, err := menu()
	if err != nil {
		return nil
	}
	items := make([]view.MenuItem, len(choices))
	for i, c := range choices {
		items[i] = view.MenuItem{Label: c.label, Value: c.value}
	}
	return items
}
