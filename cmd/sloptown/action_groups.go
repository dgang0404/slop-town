// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"slices"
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

type actionGroup struct {
	key, title string
	lines      []string // The short lines: "walk to, examine: the clerk, the guest".
	commands   []string // Every command in the group, in full.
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
	}
	type target struct {
		verbs  []string
		shown  string
		person bool
	}
	targets := map[string]*target{}
	var order []string
	for _, option := range options {
		command := workplaceCommand(actionCommand(option), scene.Workplace)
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
			t = &target{shown: shown, person: personIn(scene, name)}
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
	// Targets taking the same commands share a line.
	for _, key := range []string{"people", "things"} {
		var sets []string
		named := map[string][]string{}
		for _, name := range order {
			t := targets[name]
			if t.person != (key == "people") {
				continue
			}
			set := strings.Join(t.verbs, ", ")
			if _, ok := named[set]; !ok {
				sets = append(sets, set)
			}
			named[set] = append(named[set], t.shown)
		}
		for _, set := range sets {
			groups[key].lines = append(groups[key].lines, set+": "+strings.Join(named[set], ", "))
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
	return out, every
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
	case simulation.ActionMove, simulation.ActionGoHome, simulation.ActionGoOut, simulation.ActionGoInto, simulation.ActionEnter, simulation.ActionTravel:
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
