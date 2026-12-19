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

// The terminal, typed numbers and the page all open this same list.
func actMenu(scene simulation.Scene, town *simulation.Town, options []simulation.ActionOption, tag string) []menuChoice {
	tags := map[string]string{}
	for _, p := range scene.People {
		tags[p.Ref] = p.Tag
	}
	var choices []menuChoice
	near := 0
	var far []farTarget
	eggs := map[string][]menuChoice{}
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
		item := menuChoice{label: label + "…", items: actions}
		place := ""
		if tag == "" {
			place = eggPlace(scene, t.Name)
		}
		switch {
		case place != "" && strings.HasSuffix(t.Name, " egg"):
			if eggs[place] == nil { // Where the first stood, for all of them.
				bunch := farTarget{kind: "eggs", place: place}
				if t.InReach {
					choices = append(choices, menuChoice{value: place})
				} else {
					far = append(far, bunch)
				}
			}
			eggs[place] = append(eggs[place], item)
		case tag == "" && !t.InReach:
			kind := "things"
			if personIn(scene, t.Name) || number != "" {
				kind = "people"
			} else if strings.Contains(t.Name, "door") {
				kind = "doors"
			}
			far = append(far, farTarget{kind: kind, item: item})
		default:
			choices = append(choices, item)
		}
	}
	for i, c := range choices {
		if c.items == nil && c.value != "" {
			choices[i] = eggBunch(c.value, eggs[c.value])
		}
	}
	if tag != "" && len(choices) == 1 {
		return choices[0].items
	}
	further := furtherOff(far, eggs)
	if near == 1 && tag == "" && len(choices) == 1 {
		return append(slices.Clone(choices[0].items), further...)
	}
	return append(choices, further...)
}

// farTarget is someone or something in view and out of reach.
type farTarget struct {
	kind, place string // people, doors, things, or eggs and where they are.
	item        menuChoice
}

func eggBunch(place string, eggs []menuChoice) menuChoice {
	if len(eggs) == 1 {
		return eggs[0]
	}
	return opens("Eggs in the "+place, strconv.Itoa(len(eggs))+" kinds to choose from", eggs)
}

// furtherOff folds what's out of reach under one entry, sorted by what it is,
// so a street of front doors doesn't bury the person standing beside you.
func furtherOff(far []farTarget, eggs map[string][]menuChoice) []menuChoice {
	kinds := map[string][]menuChoice{}
	for _, t := range far {
		if t.kind == "eggs" {
			t.kind, t.item = "things", eggBunch(t.place, eggs[t.place])
		}
		kinds[t.kind] = append(kinds[t.kind], t.item)
	}
	var out []menuChoice
	for _, k := range []struct{ key, title, note string }{
		{"people", "People", "walk over to someone, or look from here"},
		{"things", "Things", "walk over to something, or look from here"},
		{"doors", "Doors", "shops and front doors in view"},
	} {
		if items := kinds[k.key]; len(items) > 0 {
			out = append(out, opens(k.title+" further off", k.note, items))
		}
	}
	return out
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
