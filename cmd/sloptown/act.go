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
		quote := ""
		if town != nil && town.Entities[t.Ref].ForSale != "" {
			quote = town.ShopQuote(scene, t.Ref)
		}
		if town != nil && t.Ref == town.Entities[scene.ObserverID].HandAsk && offers(options, simulation.ActionPitchIn) {
			actions = append(actions, pitchInChoice())
		}
		for _, o := range t.Options {
			line := sceneCommand(o, scene)
			if o.Action == simulation.ActionAccuse {
				accusations = append(accusations, menuChoice{label: line, value: line})
				continue
			}
			if o.Action == simulation.ActionMeetPlay || o.Action == simulation.ActionBand || o.Action == simulation.ActionMusic || o.Action == simulation.ActionShiftTrade {
				continue // Together, below.
			}
			choice := menuChoice{label: noted(line, scene.WorkBench), value: line}
			if quote != "" && (o.Action == simulation.ActionBuy || o.Action == simulation.ActionExamine) {
				choice.label = strings.Replace(choice.label, line, line+" — "+quote, 1)
			}
			if (o.Action == simulation.ActionAttack || o.Action == simulation.ActionCast) && (town == nil || !scene.Fighting(town, t.Ref)) {
				choice = sureToAttack(choice, t.Name)
			}
			actions = append(actions, choice)
			if typedWords && o.Action == simulation.ActionPost {
				actions = append(actions, ownLetter(o.Args.Target))
			}
		}
		actions = append(actions, meetMenu(scene, t.Options, "")...) // songs.go
		actions = append(actions, bandMenu(scene, t.Options, "")...)
		actions = append(actions, passMenu(scene, t.Options, "")...)
		actions = append(actions, tradeMenu(scene, t.Options, "")...) // shift_trade.go
		if len(accusations) > 0 {
			actions = append(actions, submenu("accuse them", accusations))
		}
		if typedWords && town != nil && slices.ContainsFunc(t.Options, func(o simulation.ActionOption) bool { return o.Action == simulation.ActionSpeak }) {
			if left := town.FreeLinesFor(scene.ObserverID, t.Ref); left > 0 {
				actions = append(actions, freeLineMenu(t.Name, left)) // free_lines.go
			}
		}
		if c, ok := throughDoor(t.Name, scene, options); ok {
			actions = append([]menuChoice{c}, actions...)
		}
		for i := range actions {
			actions[i].of = t.Name // The one thing in reach is listed without its name.
		}
		item := menuChoice{label: label + "…", items: actions, of: t.Name}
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
	if tag == "" {
		choices = append(choices, sightingChoices(scene, options)...)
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
		choices = slices.Clone(choices[0].items)
	}
	// A group has no individual target, so LocalActions cannot list it.
	if tag == "" && offers(options, simulation.ActionAskTable) {
		group := []menuChoice{groupTalkChoice()}
		if scene.HeardGroup(town) {
			group[0] = joinGroupChoice()
		}
		if offers(options, simulation.ActionListen) {
			group = append(group, listenChoice())
		}
		choices = append(group, choices...)
	}
	return append(choices, further...)
}

// sureToAttack asks first (owner, 20 December 2026): attack stands in a list
// among greeting and talking, where a slip is easy and can't be taken back. No
// comes first, and a fight that's already on isn't asked about at every blow.
// Typing the whole command is plain enough.
func sureToAttack(c menuChoice, name string) menuChoice {
	label, note, noted := strings.Cut(c.label, noteMark)
	if label += "…"; noted {
		label += noteMark + note
	}
	if strings.HasPrefix(c.value, "cast ") {
		return menuChoice{label: label, sure: capitalized(c.value) + "? Hurting someone can damage your reputation and bring the law.", items: []menuChoice{
			{label: "Cancel", value: menuBack}, {label: "Yes, " + c.value, value: c.value},
		}}
	}
	return menuChoice{label: label, sure: "Are you sure you want to attack " + name + "?", items: []menuChoice{
		{label: "No, don't attack " + name + noteMark + "nothing happens", value: menuBack},
		{label: "Yes, attack " + name + " — risk your reputation and trouble with the law", value: c.value},
	}}
}

// throughDoor is going in by a door in view: home, or a shop. Going into a
// place is offered by the place's name, so the door itself didn't have it.
func throughDoor(door string, scene simulation.Scene, options []simulation.ActionOption) (menuChoice, bool) {
	place, ok := strings.CutPrefix(door, "door of ")
	if !ok {
		return menuChoice{}, false
	}
	place = strings.TrimPrefix(place, "the ")
	for _, o := range options {
		if o.Action == simulation.ActionGoHome && strings.HasPrefix(place, "your home") ||
			o.Action == simulation.ActionGoInto && strings.TrimSuffix(place, "'s") == strings.TrimSuffix(o.Args.Target, "'s") ||
			o.Action == simulation.ActionEnter && place == scene.Workplace {
			line := sceneCommand(o, scene)
			return menuChoice{label: noted(line, scene.WorkBench), value: line}, true
		}
	}
	return menuChoice{}, false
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
		if option.value == menuBack && len(p.levels) > 1 {
			p.levels = p.levels[:len(p.levels)-1]
			break
		}
		if option.sure != "" {
			fmt.Fprintln(out, option.sure)
		}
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
	confirmTransfers(items)
	picker := actPicker{&scene, [][]menuChoice{items}}
	picker.show(out)
	return picker, nil
}

// sightingChoices are the menu's entries for an animal or a bug seen on the
// map (sightings.go): keep watching the animal, catch or look at the bug.
func sightingChoices(scene simulation.Scene, options []simulation.ActionOption) []menuChoice {
	var out []menuChoice
	for _, s := range scene.Sightings {
		var actions []menuChoice
		for _, o := range options {
			if s.Kind == simulation.SightAnimal && o.Action == simulation.ActionWildlife ||
				s.Kind == simulation.SightBug && o.Action == simulation.ActionBugs && (o.Args.Body == "catch" || o.Args.Body == "") {
				line := sceneCommand(o, scene)
				actions = append(actions, menuChoice{label: noted(line, scene.WorkBench), value: line, of: s.Name})
			}
		}
		if len(actions) > 0 {
			out = append(out, menuChoice{label: s.Name + "…", items: actions, of: s.Name})
		}
	}
	for _, o := range options { // The stairs on the map: up from the foot, down from the head.
		if o.Action != simulation.ActionMove || o.Args.Direction != simulation.Up && o.Args.Direction != simulation.Down {
			continue
		}
		name := simulation.StairsUp
		if o.Args.Direction == simulation.Down {
			name = simulation.StairsDown
		}
		line := sceneCommand(o, scene)
		out = append(out, menuChoice{label: name + "…", items: []menuChoice{{label: noted(line, scene.WorkBench), value: line, of: name}}, of: name})
	}
	return out
}

// Every route to a transfer asks the same question, including the numbered
// Act menu and the menu for a carried object. Typing the command still works.
func confirmTransfers(items []menuChoice) {
	for i, c := range items {
		if c.items != nil {
			confirmTransfers(c.items)
			continue
		}
		if !(strings.HasPrefix(c.value, "give ") || strings.HasPrefix(c.value, "gift ")) || !strings.Contains(c.value, " to ") {
			continue
		}
		items[i] = menuChoice{label: c.label, of: c.of, sure: capitalized(c.value) + "?", items: []menuChoice{
			{label: "Cancel", value: menuBack},
			{label: "Confirm — " + c.value, value: c.value},
		}}
	}
}
