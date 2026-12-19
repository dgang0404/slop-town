// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

type menuChoice struct {
	label, value string
	items        []menuChoice // A choice that opens to more (action_groups.go).
	ask          string       // What to type after value to finish it, such as "Your letter": the only choices that need typing.
	ends         string       // On the choice that ends a question: what is being asked, such as "Talking with Ana Kim".
	quick        bool         // Wanted often enough for a place of its own on the page.
}
type menuSource func() ([]menuChoice, *simulation.Scene, error)
type readMenuLine func(menuSource, bool, <-chan time.Time) (string, *simulation.Scene, error)

func (s townSession) menu(cmd townCommand) ([]menuChoice, *simulation.Scene, error) {
	var choices []menuChoice
	leads := menuChoice{label: leadsCommand, value: leadsCommand}
	if question := cmd.question(); question != nil {
		groups := map[string]int{} // Where each submenu sits in the menu (talk_groups.go).
		for i, option := range question.options {
			n := strconv.Itoa(i + 1)
			c := menuChoice{label: n + ". " + option.label, value: n}
			if option.group == "" || question.groupSize(option.group) < 2 {
				choices = append(choices, c)
				continue
			}
			at, ok := groups[option.group]
			if !ok {
				at = len(choices)
				groups[option.group] = at
				choices = append(choices, menuChoice{label: option.group})
			}
			choices[at].items = append(choices[at].items, c)
		}
		if question == &cmd.speech && question.repeatNumber == 0 {
			leads.label = "See who else you could ask" // Not a line to say.
			choices = append(choices, leads)
		}
		return append(choices, s.endOf(&cmd, question)), nil, nil
	}
	scene, err := s.observe()
	if err != nil {
		return nil, nil, err
	}
	options, err := s.available()
	if err != nil {
		return nil, nil, err
	}
	if len(options) > 0 && options[0].Action == simulation.ActionSport && strings.Contains(options[0].Args.Body, " ") {
		for i, o := range options {
			_, label, _ := strings.Cut(o.Args.Body, " ")
			choices = append(choices, menuChoice{label: strconv.Itoa(i+1) + ". " + label, value: o.Args.Body})
		}
		return choices, &scene, nil
	}
	if s.liveTown != nil {
		if b := s.liveTown(); b != nil {
			if items := b.TaskOptions(s.player); len(items) > 0 {
				for _, line := range items {
					choices = append(choices, menuChoice{label: line, value: line})
				}
				return choices, &scene, nil
			}
		}
	}
	var more []menuChoice
	for _, c := range []menuChoice{{label: "calendar", value: "calendar"}, {label: "story", value: "story"}, {label: "book", value: "book"}, {label: "export book", value: "export book"}, {label: "journal", value: "journal"}, {label: peopleCommand, value: peopleCommand},
		{label: "journal accounts", value: "journal accounts"}, leads, {label: firstSightingsCommand, value: firstSightingsCommand}, {label: lastSightingsCommand, value: lastSightingsCommand},
		{label: "export journal", value: "export journal"}, {label: "export illustrated journal", value: "export illustrated journal"}, {label: "help", value: "help"}, {label: "quit", value: "quit"}} {
		c.label = noted(c.label, scene.Difficulty, scene.WorkBench) // Only the label: choosing sends the bare command.
		more = append(more, c)
	}
	look := menuChoice{label: noted("look", scene.Difficulty, scene.WorkBench), value: "look"}
	if items := actMenu(scene, sessionTown(s), options, ""); len(items) > 0 {
		choices = append(choices, menuChoice{label: actLabel, items: items})
	}
	choices = append(choices, talkMenu(scene, options)...)
	rest := s.restOfMenu(scene, options, look, more)
	if games := gameMenu(sessionTown(s), s.player); len(games) > 0 {
		// At a card table, the hand comes first and the rest stays a step away.
		choices = append(games, menuChoice{label: "Everything else…", items: append(choices, rest...)})
	} else {
		choices = append(choices, rest...)
	}
	if len(scene.Townsfolk) > 0 {
		nameMenu(choices, personNames(scene.Townsfolk))
	}
	return choices, &scene, nil
}

// endOf is the choice that ends an open question, saying which it is.
func (s townSession) endOf(cmd *townCommand, question *promptChoice) menuChoice {
	if question != &cmd.speech {
		return menuChoice{label: "Never mind", value: "cancel", ends: "Which " + question.phrase + " do you mean?"}
	}
	who := cmd.target.phrase
	if cmd.Action == simulation.ActionAskTable {
		who = "everyone at the table"
	} else if town := sessionTown(s); town != nil {
		if e, ok := town.Entities[cmd.target.ref]; ok {
			who = e.Name
		}
	}
	return menuChoice{label: "End the conversation", value: "cancel", ends: "Talking with " + who}
}

// endsTalk reports whether a line typed in a conversation means to end it.
func endsTalk(line string) bool {
	switch line {
	case "cancel", "cancle", "bye", "goodbye", "good bye", "end", "end conversation", "end the conversation", "stop", "stop talking", "leave", "leave conversation", "never mind":
		return true
	}
	return false
}

// talkMenu is who there is to talk to now, a table of people among them, and
// listening. They used to be found only under each person's name and deep in
// “Your time…” (owner's playtest, 19 December 2026).
func talkMenu(scene simulation.Scene, options []simulation.ActionOption) []menuChoice {
	var talk, listen []menuChoice
	for _, o := range options {
		switch o.Action {
		case simulation.ActionAskTable:
			talk = append([]menuChoice{{label: "Everyone at the table", value: "talk to the table"}}, talk...)
		case simulation.ActionSpeak:
			value := "talk to the " + o.Args.Target // The lines themselves come once the talk is open.
			if !slices.ContainsFunc(talk, func(c menuChoice) bool { return c.value == value }) {
				talk = append(talk, menuChoice{label: o.Args.Target, value: value})
			}
		case simulation.ActionListen:
			listen = []menuChoice{{label: "Listen to what's around you", value: "listen", quick: true}}
		}
	}
	if len(talk) > 0 {
		return append([]menuChoice{{label: "Talk to…", items: talk, quick: true}}, listen...)
	}
	return listen
}

// gameMenu is what the player can choose at their card table now.
func gameMenu(town *simulation.Town, player string) []menuChoice {
	if town == nil {
		return nil
	}
	var out []menuChoice
	for _, c := range town.GameChoices(player) {
		out = append(out, menuChoice{label: c.Label, value: actionCommand(simulation.ActionOption{Action: c.Action}) + " " + c.Body})
	}
	return out
}

func (s townSession) restOfMenu(scene simulation.Scene, options []simulation.ActionOption, look menuChoice, more []menuChoice) []menuChoice {
	choices := []menuChoice{look}
	choices = append(choices, observationMenu(scene, options)...)
	choices = append(choices, actionTree(options, scene)...)
	for _, o := range options {
		if o.Action == simulation.ActionWork {
			for _, line := range []string{"work easy", "work hard", "work choices", "work sort"} {
				choices = append(choices, menuChoice{label: line, value: line})
			}
			break
		}
	}
	choices = append(choices, s.personalMenu(scene, options)...)
	if saves := s.slotMenu(scene); len(saves) > 0 {
		choices = append(choices, menuChoice{label: "Saved games…", items: saves})
	}
	return append(choices, menuChoice{label: "Journal and more…", items: more})
}

// The page and the keyboard editor render their own labels outside the
// transcript writer. The command is named the same way, since it is printed
// as if typed: “talk to Ana Kim”, not “talk to the Ana Kim”.
func nameMenu(choices []menuChoice, names *strings.Replacer) {
	for i := range choices {
		choices[i].label = names.Replace(choices[i].label)
		choices[i].value = names.Replace(choices[i].value)
		nameMenu(choices[i].items, names)
	}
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
	return asMenuItems(choices)
}

func asMenuItems(choices []menuChoice) []view.MenuItem {
	items := make([]view.MenuItem, len(choices))
	for i, c := range choices {
		items[i] = view.MenuItem{Label: c.label, Value: c.value, Ask: c.ask, Act: c.label == actLabel, Ends: c.ends, Quick: c.quick}
		if c.items != nil {
			items[i].Items = asMenuItems(c.items)
		}
	}
	return items
}

// observationMenu uses the same tags as the two printed lists. A place
// number belongs to travel and a person number belongs to the local map.
func observationMenu(scene simulation.Scene, options []simulation.ActionOption) []menuChoice {
	var items []menuChoice
	if m := scene.TownMap; m != nil {
		destinations := []menuChoice{{label: "Read the town map in words", value: mapInWords}, {label: "See it drawn", value: "town map"}}
		if scene.FastTravel {
			for _, st := range m.Streets {
				for _, p := range st.Places {
					destinations = append(destinations, menuChoice{label: "Travel to " + p.Tag + " · " + p.Name + " · " + st.Name, value: "travel to " + p.Tag})
				}
			}
		}
		items = append(items, menuChoice{label: "Town map…", items: destinations})
	}
	examinable := map[string]bool{}
	for _, o := range options {
		if o.Action == simulation.ActionExamine {
			examinable[o.Args.Target] = true
		}
	}
	var closer []menuChoice
	tagged := map[string]bool{}
	count := map[string]int{}
	for _, p := range scene.People {
		count[p.Tag]++
	}
	for _, p := range scene.People {
		if !examinable[p.Name] {
			continue
		}
		label := p.Tag + " · " + p.Name
		if p.State != "" {
			label += ", " + p.State
		}
		target := p.Tag
		if count[p.Tag] > 1 {
			target = p.Name
		}
		closer = append(closer, menuChoice{label: label, value: "examine " + target})
		tagged[p.Name] = true
	}
	// Include every other observed target, including doors with custom
	// names and people beyond the last number.
	for _, o := range options {
		if o.Action == simulation.ActionExamine && !tagged[o.Args.Target] {
			cmd := sceneCommand(o, scene)
			closer = append(closer, menuChoice{label: cmd, value: cmd})
		}
	}
	if len(closer) > 0 {
		items = append(items, menuChoice{label: "Look closer…", items: closer})
	}
	return items
}
