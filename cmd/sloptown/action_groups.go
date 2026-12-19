// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// The action list, grouped by what the player wants to do
// (docs/plans/terminal.md, step 3). In a busy place the full list ran to
// forty lines: each egg had its own walk and examine lines between the
// people and the doors. "actions" now shows a line for each group, and
// things that take the same commands share a line; "actions all" gives every
// command in full, and "actions people" and the like open one group. The
// Up/Down menu still offers every command.

// foldAfter is a handful. A short street has fewer people than this, and fewer
// kinds of egg, so its list stays as it is. More than that is one entry that
// opens, which a screen reader can land on instead of a long run of names.
const foldAfter = 5

type actionGroup struct {
	key, title string
	lines      []string // The short lines: "walk to, examine: the clerk, the guest".
	commands   []string // Every command in the group, in full.
	opened     []string // When set, "actions <key>" prints these instead of every command.
}

var actionGroupKeys = []string{"going", "people", "things", "your time", "other"}

// groupActions sorts the commands into groups, keeping the order they came
// in, and gives every command in the game's own order too, for actions all.
func groupActions(options []simulation.ActionOption, scene simulation.Scene) ([]actionGroup, []string) {
	var every []string
	groups := map[string]*actionGroup{
		"going":     {key: "going", title: "Going"},
		"people":    {key: "people", title: "People"},
		"things":    {key: "things", title: "Things"},
		"your time": {key: "your time", title: "Your time"},
		"other":     {key: "other", title: "Other"},
		"eggs":      {key: "eggs", title: "The eggs"},
	}
	targets := map[string]*listedTarget{}
	var order []string
	for _, option := range options {
		command := sceneCommand(option, scene)
		full := noted(command, scene.Difficulty, scene.WorkBench)
		every = append(every, full)
		name := option.Args.Target
		switch {
		case going(option.Action):
			groups["going"].commands = append(groups["going"].commands, full)
			groups["going"].lines = append(groups["going"].lines, command)
			continue
		case name == "" && option.Args.Container == "":
			groups["your time"].commands = append(groups["your time"].commands, full)
			groups["your time"].lines = append(groups["your time"].lines, command)
			continue
		}
		verb, shown, ok := splitCommand(command, name)
		if !ok || option.Args.Container != "" || option.Action == simulation.ActionCall || option.Action == simulation.ActionPost {
			groups["other"].commands = append(groups["other"].commands, full)
			groups["other"].lines = append(groups["other"].lines, command)
			continue
		}
		t := targets[name]
		if t == nil {
			t = &listedTarget{shown: shown, person: personIn(scene, name)}
			targets[name] = t
			order = append(order, name)
		}
		t.verbs = append(t.verbs, verb)
		if personal(option.Action) {
			t.person = true
		}
		key := "things"
		if t.person {
			key = "people"
		}
		groups[key].commands = append(groups[key].commands, full)
	}
	markEggBunches(scene, targets, order)
	// Targets taking the same commands share a line. A long run of people, or
	// of eggs in one place, is one entry instead.
	people := 0
	for _, name := range order {
		if targets[name].person {
			people++
		}
	}
	foldPeople := people > foldAfter
	for _, key := range []string{"people", "things"} {
		var sets []string
		named := map[string][]string{}
		var eggs []string
		eggLines := map[string][]string{}
		for _, name := range order {
			t := targets[name]
			if t.person != (key == "people") {
				continue
			}
			if key == "people" && foldPeople {
				groups[key].opened = append(groups[key].opened, strings.Join(t.verbs, ", ")+": "+t.shown)
				continue
			}
			if t.egg != "" {
				if _, ok := eggLines[t.egg]; !ok {
					eggs = append(eggs, t.egg)
				}
				eggLines[t.egg] = append(eggLines[t.egg], strings.Join(t.verbs, ", ")+": "+t.shown)
				continue
			}
			set := strings.Join(t.verbs, ", ")
			if _, ok := named[set]; !ok {
				sets = append(sets, set)
			}
			named[set] = append(named[set], t.shown)
		}
		if foldPeople && key == "people" {
			groups[key].lines = []string{"the people here…"}
			continue
		}
		for _, set := range sets {
			groups[key].lines = append(groups[key].lines, set+": "+strings.Join(named[set], ", "))
		}
		for _, title := range eggs {
			if groups["eggs"].title == "The eggs" {
				groups["eggs"].title = title
			} else {
				groups["eggs"].title = "Eggs"
			}
			groups["eggs"].opened = append(groups["eggs"].opened, eggLines[title]...)
			groups[key].lines = append(groups[key].lines, title+"…")
		}
	}
	// A person spoken of in the other group's commands moves them all: the
	// split is only for reading.
	var out []actionGroup
	for _, key := range actionGroupKeys {
		if g := groups[key]; len(g.commands) > 0 {
			out = append(out, *g)
		}
	}
	if g := groups["eggs"]; len(g.opened) > 0 {
		out = append(out, *g)
	}
	return out, every
}

// markEggBunches names a long run of eggs kept in one place, so the list can
// offer that place instead of every kind.
// listedTarget is one thing or person the action list can name.
type listedTarget struct {
	verbs  []string
	shown  string
	person bool
	egg    string // "the eggs in the laying coop", when this is one of a long run of eggs in one place.
}

func markEggBunches(scene simulation.Scene, targets map[string]*listedTarget, order []string) {
	byPlace := map[string][]string{}
	var places []string
	for _, name := range order {
		t := targets[name]
		if t.person || !strings.HasSuffix(name, " egg") {
			continue
		}
		place := eggPlace(scene, name)
		if place == "" {
			continue
		}
		if _, ok := byPlace[place]; !ok {
			places = append(places, place)
		}
		byPlace[place] = append(byPlace[place], name)
	}
	for _, place := range places {
		if len(byPlace[place]) <= foldAfter {
			continue
		}
		title := "the eggs in the " + place
		for _, name := range byPlace[place] {
			targets[name].egg = title
		}
	}
}

// eggPlace is the container these eggs are in, when every one of that kind
// the player can see is in the same place.
func eggPlace(scene simulation.Scene, name string) string {
	var place string
	for _, d := range scene.Details {
		if d.Label != name || d.Holder == "" {
			continue
		}
		h := scene.Details[d.Holder]
		if h.Label == "" {
			continue
		}
		label := strings.TrimPrefix(strings.TrimPrefix(h.Label, "open "), "closed ")
		if place == "" {
			place = label
			continue
		}
		if place != label {
			return ""
		}
	}
	return place
}

// splitCommand finds the verb and how the target reads in a command such as
// "knock on the painted door".
func splitCommand(command, name string) (verb, shown string, ok bool) {
	for _, tail := range []string{" the " + name, " " + name} {
		if strings.HasSuffix(command, tail) {
			return strings.TrimSuffix(command, tail), strings.TrimPrefix(tail, " "), true
		}
	}
	return "", "", false
}

func going(action simulation.ActionKind) bool {
	switch action {
	case simulation.ActionMove, simulation.ActionGoHome, simulation.ActionGoOut, simulation.ActionGoInto, simulation.ActionEnter, simulation.ActionTravel, simulation.ActionGoField:
		return true
	}
	return false
}

// personal reports whether an action is only ever done to a person.
func personal(action simulation.ActionKind) bool {
	switch action {
	case simulation.ActionSpeak, simulation.ActionGreet, simulation.ActionIntroduce, simulation.ActionAttack, simulation.ActionArrest, simulation.ActionTrain:
		return true
	}
	return false
}

// personIn reports whether the player sees this target as a person: one of
// the town's people by name, someone they knew before the story, or a face
// with a look on it. A stranger at a distance can still land among things
// until the simulation marks people in the scene (docs/plans/terminal.md).
func personIn(scene simulation.Scene, name string) bool {
	if slices.Contains(scene.Townsfolk, name) || slices.ContainsFunc(scene.KnownBefore, func(t simulation.ObservedTarget) bool { return strings.EqualFold(t.Name, name) }) {
		return true
	}
	for _, d := range scene.Details {
		if strings.EqualFold(d.Label, name) && (d.Recognition != "" || d.Expression != "") {
			return true
		}
	}
	return false
}

// showActions prints the grouped list, every command, or one group.
func showActions(out io.Writer, groups []actionGroup, every []string, which string) bool {
	if which == "all" {
		fmt.Fprintln(out, "Available actions")
		for _, c := range every {
			fmt.Fprintln(out, "  "+c)
		}
		return true
	}
	if which != "" {
		for _, g := range groups {
			if g.key == which || g.key == strings.TrimSuffix(which, "s") {
				fmt.Fprintln(out, g.title)
				if len(g.opened) > 0 {
					for _, l := range g.opened {
						fmt.Fprintln(out, "  "+l)
					}
					return true
				}
				for _, c := range g.commands {
					fmt.Fprintln(out, "  "+c)
				}
				return true
			}
		}
		return false
	}
	fmt.Fprintln(out, "Available actions")
	var keys []string
	for _, g := range groups {
		if g.key == "eggs" {
			keys = append(keys, "actions eggs")
			continue
		}
		keys = append(keys, "actions "+g.key)
		if g.key == "people" || g.key == "things" {
			fmt.Fprintf(out, "  %s\n", g.title) // A line for each set of commands.
			for _, l := range g.lines {
				fmt.Fprintln(out, "    "+l)
			}
			continue
		}
		fmt.Fprintf(out, "  %s: %s\n", g.title, strings.Join(g.lines, ", "))
	}
	fmt.Fprintf(out, "Type actions all for every command in full, or open a group: %s.\n", strings.Join(keys, ", "))
	return true
}

// The Up and Down menu as a tree (the owner's request, 13 December 2026: the
// whole game playable with two keys to flip through choices and Enter, by a
// player who can't see the screen, and in a big town the full list ran off
// it). The top lists the kinds of thing to do; Enter opens one. People and
// things each open to what can be done with them, and every list after the
// top ends with "back". A kind with one choice is that choice.
const menuBack = "back"

func actionTree(options []simulation.ActionOption, scene simulation.Scene) []menuChoice {
	type target struct {
		shown   string
		person  bool
		choices []menuChoice
	}
	kinds := map[string][]menuChoice{}
	var accusations []menuChoice
	targets := map[string]*target{}
	var order []string
	for _, option := range options {
		// GoInto destinations were already restricted to visible or remembered places.
		if option.Action != simulation.ActionGoInto && option.Action != simulation.ActionPost && option.Action != simulation.ActionCall && option.Args.Target != "" && len(scene.MatchingTargets(option.Args.Target)) == 0 ||
			option.Args.Container != "" && len(scene.MatchingTargets(option.Args.Container)) == 0 {
			continue
		}
		command := sceneCommand(option, scene)
		choice := menuChoice{label: noted(command, scene.Difficulty, scene.WorkBench), value: command}
		name := option.Args.Target
		switch {
		case going(option.Action):
			kinds["going"] = append(kinds["going"], choice)
			continue
		case name == "" && option.Args.Container == "":
			if option.Action == simulation.ActionPoker && option.Args.Body != "" {
				continue // The hand has a place of its own (gameMenu).
			}
			kinds["your time"] = append(kinds["your time"], choice)
			switch option.Action {
			case simulation.ActionSleep:
				kinds["your time"] = append(kinds["your time"], hoursOf("sleep", 5, 14))
			case simulation.ActionNap:
				kinds["your time"] = append(kinds["your time"], hoursOf("nap", 1, 4))
			}
			continue
		}
		_, shown, ok := splitCommand(command, name)
		if !ok || option.Args.Container != "" || option.Action == simulation.ActionCall || option.Action == simulation.ActionPost {
			if option.Action == simulation.ActionAccuse {
				accusations = append(accusations, choice)
				continue
			}
			kinds["other"] = append(kinds["other"], choice)
			if option.Action == simulation.ActionPost {
				kinds["other"] = append(kinds["other"], ownLetter(name))
			}
			continue
		}
		t := targets[name]
		if t == nil {
			t = &target{shown: shown, person: personIn(scene, name)}
			targets[name] = t
			order = append(order, name)
		}
		t.person = t.person || personal(option.Action)
		t.choices = append(t.choices, choice)
	}
	placeOf := map[string]string{}
	eggCount := map[string]int{}
	peopleN := 0
	for _, name := range order {
		t := targets[name]
		if t.person {
			peopleN++
			continue
		}
		if p := eggPlace(scene, name); p != "" {
			placeOf[name] = p
			eggCount[p]++
		}
	}
	var people, things []menuChoice
	bunched := map[string]bool{}
	for _, name := range order {
		t := targets[name]
		item := submenu(t.shown, t.choices)
		if t.person {
			people = append(people, item)
			continue
		}
		if p := placeOf[name]; p != "" && eggCount[p] > foldAfter {
			if !bunched[p] {
				var eggs []menuChoice
				for _, n := range order {
					if placeOf[n] == p {
						eggs = append(eggs, submenu(targets[n].shown, targets[n].choices))
					}
				}
				things = append(things, submenu("the eggs in the "+p, eggs))
				bunched[p] = true
			}
			continue
		}
		things = append(things, item)
	}
	if peopleN > foldAfter {
		kinds["people"] = []menuChoice{submenu("the people here", people)}
	} else {
		kinds["people"] = people
	}
	kinds["things"] = things
	if len(accusations) > 0 {
		kinds["other"] = append(kinds["other"], submenu("accuse someone", accusations))
	}
	var top []menuChoice
	for _, k := range []struct{ key, title string }{{"going", "Go"}, {"people", "People"}, {"things", "Things"}, {"your time", "Your time"}, {"other", "Other"}} {
		if len(kinds[k.key]) > 0 {
			top = append(top, submenu(k.title, kinds[k.key]))
		}
	}
	return top
}

// ownLetter offers a letter in the player's own words.
func ownLetter(name string) menuChoice {
	return menuChoice{label: "write to the " + name + " in your own words…", value: "write to the " + name + ": ", ask: "Your letter"}
}

// hoursOf offers a sleep or a nap by the hour, for each length the game takes.
func hoursOf(verb string, least, most int) menuChoice {
	var hours []menuChoice
	for n := least; n <= most; n++ {
		line := verb + " " + strconv.Itoa(n)
		label := line + " hours"
		if n == 1 {
			label = line + " hour"
		}
		hours = append(hours, menuChoice{label: label, value: line})
	}
	return menuChoice{label: verb + " for so many hours…", items: hours}
}

// submenu is a choice that opens to these, or the one choice itself.
func submenu(title string, choices []menuChoice) menuChoice {
	if len(choices) == 1 && choices[0].items == nil {
		return choices[0]
	}
	return menuChoice{label: title + "…", items: choices}
}
