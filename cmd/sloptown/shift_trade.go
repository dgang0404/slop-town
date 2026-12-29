// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// Trading shifts, as it's typed and picked (simulation/shift_trade.go).

func tradeCommand(a simulation.ActionArgs) string {
	give := ""
	if a.Place != "" {
		give = " for " + a.Place
	}
	switch a.Stream {
	case "yes":
		return "take the shift"
	case "no":
		return "turn down the shift"
	case "off":
		return "call off the shift " + a.Body
	case "take":
		return "take " + a.Target + "'s shift " + a.Body + give
	}
	return "ask " + a.Target + " to take my shift " + a.Body + give
}

// tradeMenu is the shifts that could be traded with somebody near: the one named, or
// whoever the options are for.
func tradeMenu(scene simulation.Scene, options []simulation.ActionOption, name string) (items []menuChoice) {
	var who string
	var days []string
	asks := map[string][]menuChoice{}
	var takes []menuChoice
	for _, o := range options {
		if o.Action != simulation.ActionShiftTrade || o.Args.Target == "" || name != "" && o.Args.Target != name {
			continue
		}
		who = o.Args.Target
		command, day := sceneCommand(o, scene), o.Args.Body
		if o.Args.Stream == "take" {
			takes = append(takes, explained(capitalized(day), command, "they'll say what they'd give you for it"))
			continue
		}
		if !slices.Contains(days, day) {
			days = append(days, day)
		}
		label, note := "For nothing", "as a kindness; it helps if they like you"
		if o.Args.Place != "" {
			label, note = "For "+o.Args.Place, "once they've done it"
		}
		asks[day] = append(asks[day], explained(label, command, note))
	}
	var ask []menuChoice
	for _, day := range days {
		command := "ask " + who + " to take my shift " + day + " for "
		asks[day] = append(asks[day], menuChoice{label: "For something else…" + noteMark + "a sum, or a thing you're carrying", value: command, ask: "What you'd give them"})
		ask = append(ask, opens(capitalized(day), "what you'd give them for it", asks[day]))
	}
	if len(ask) > 0 {
		items = append(items, opens("Ask "+who+" to take a shift of yours", "they get the day's pay, and you get the day off", ask))
	}
	if len(takes) > 0 {
		items = append(items, opens("Take a shift of "+who+"'s", "you do their work and get the pay", takes))
	}
	return items
}

// tradesMenu is the same for everybody near, whoever's asking you, and what's agreed.
func tradesMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption) (items []menuChoice) {
	if town == nil {
		return nil
	}
	var seen []string
	for _, o := range options {
		if o.Action != simulation.ActionShiftTrade {
			continue
		}
		switch {
		case o.Args.Stream == "yes":
			items = append(items, explained("Take "+town.AskedForShift()+"'s shift", "take the shift", "you do their work and get the pay"))
		case o.Args.Stream == "no":
			items = append(items, explained("Turn "+town.AskedForShift()+" down", "turn down the shift", "not this time"))
		case !slices.Contains(seen, o.Args.Target):
			seen = append(seen, o.Args.Target)
			items = append(items, tradeMenu(scene, options, o.Args.Target)...)
		}
	}
	_, days := town.ShiftsAgreed(scene)
	for _, day := range days {
		items = append(items, explained("Call off the shift "+day, "call off the shift "+day, "they'll be a little put out"))
	}
	return items
}
