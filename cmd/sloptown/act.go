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

const actLabel = "Act…"

// The terminal, typed numbers and the page all open this same list.
func actMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption, tag string) []menuChoice {
	tags := map[string]string{}
	for _, p := range scene.People {
		tags[p.Ref] = p.Tag
	}
	var choices []menuChoice
	near := 0
	for _, t := range scene.LocalActions(town, options) {
		number := tags[t.Ref]
		if tag != "" && tag != number {
			continue
		}
		label := t.Name
		if number != "" {
			label = number + " · " + label
		}
		if t.InReach {
			near++
		} else if place := scene.Details[t.Ref].Location; place != "" {
			label += ", " + place
		}
		var actions, accusations []menuChoice
		for _, o := range t.Options {
			line := sceneCommand(o, scene)
			if o.Action == simulation.ActionAccuse {
				accusations = append(accusations, menuChoice{label: line, value: line})
				continue
			}
			actions = append(actions, menuChoice{label: noted(line, scene.Difficulty, scene.WorkBench), value: line})
			if o.Action == simulation.ActionPost {
				actions = append(actions, ownLetter(o.Args.Target))
			}
		}
		if len(accusations) > 0 {
			actions = append(actions, submenu("accuse them", accusations))
		}
		choices = append(choices, menuChoice{label: label + "…", items: actions})
	}
	if tag != "" && len(choices) == 1 {
		return choices[0].items
	}
	if near == 1 && tag == "" {
		first := slices.Clone(choices[0].items)
		if len(choices) > 1 {
			first = append(first, menuChoice{label: "Other people and things…", items: choices[1:]})
		}
		return first
	}
	return choices
}

// Typed Act also works over a line stream. Keep the observed scene until
// the player chooses a command so a later movement cannot change its target.
type actPicker struct {
	scene  *simulation.Scene
	levels [][]menuChoice
}

func (p *actPicker) menu() []menuChoice {
	options := slices.Clone(p.levels[len(p.levels)-1])
	if len(p.levels) > 1 {
		options = append(options, menuChoice{label: "Back", value: "back"})
	}
	options = append(options, menuChoice{label: "Cancel", value: "cancel", ends: "What's near me"})
	for i := range options {
		number := strconv.Itoa(i + 1)
		options[i] = menuChoice{label: number + ". " + options[i].label, value: number}
	}
	return options
}
func (p *actPicker) show(out io.Writer) {
	for _, option := range p.menu() {
		fmt.Fprintln(out, option.label)
	}
}

func (p *actPicker) choose(line string, out io.Writer) (string, *simulation.Scene) {
	current := p.levels[len(p.levels)-1]
	n, err := strconv.Atoi(line)
	switch {
	case line == "cancel" || n == len(p.menu()):
		*p = actPicker{}
		return "", nil
	case len(p.levels) > 1 && (line == "back" || n == len(current)+1):
		p.levels = p.levels[:len(p.levels)-1]
	case err != nil:
		*p = actPicker{}
		return line, nil
	case n >= 1 && n <= len(current):
		option := current[n-1]
		if option.ask != "" {
			*p = actPicker{}
			fmt.Fprintf(out, "Type %s, then what you want it to say.\n", strings.TrimSpace(option.value))
			return "", nil
		}
		if len(option.items) == 0 {
			scene := p.scene
			*p = actPicker{}
			return option.value, scene
		}
		p.levels = append(p.levels, option.items)
	}
	p.show(out)
	return "", nil
}

func (s townSession) openAct(line string, out io.Writer) (actPicker, error) {
	scene, err := s.observe()
	if err != nil {
		return actPicker{}, err
	}
	options, err := s.available()
	if err != nil {
		return actPicker{}, err
	}
	tag := strings.TrimSpace(strings.TrimPrefix(line, "act"))
	items := actMenu(scene, sessionTown(s), options, tag)
	if len(items) == 0 {
		fmt.Fprintln(out, "No matching choices. Try Act again or use the full menu.")
		return actPicker{}, nil
	}
	if len(scene.Townsfolk) > 0 {
		nameMenu(items, personNames(scene.Townsfolk))
	}
	picker := actPicker{&scene, [][]menuChoice{items}}
	picker.show(out)
	return picker, nil
}
