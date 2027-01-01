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
	ink          string
	shiftTitle   string
	reminder     string
	terminalOnly bool         // Keep keyboard commands out of the graphical Play panel.
	items        []menuChoice // A choice that opens to more (action_groups.go).
	ask          string       // What to type after value to finish it, such as "Your letter": the only choices that need typing.
	ends         string       // On the choice that ends a question: what is being asked, such as "Talking with Ana Kim".
	act          bool         // The list of what is near, which has a button and a key of its own.
	quick        bool         // Wanted often enough for a place of its own on the page.
	of           string       // The thing this is about, as the map names it: a click on it opens this (view.js).
	stay         bool         // Choosing it leaves the same list open, as a setting does: there may be another to change.
	sure         string       // Asked before going on, when the choice could be a mistake: "Are you sure…?"
	back         string       // On a word to flip: Left gives this, the word before; Right and Enter give value (careful_talk.go).
}
type menuSource func() ([]menuChoice, *simulation.Scene, error)
type readMenuLine func(menuSource, bool, <-chan time.Time) (string, *simulation.Scene, error)

func (s townSession) menu(cmd townCommand) ([]menuChoice, *simulation.Scene, error) {
	choices, scene, err := s.menuNow(cmd)
	if s.tips.hidden() {
		withoutTips(choices)
	}
	s.clock.labels(choices)
	if s.paints != nil && s.paints.on {
		names := map[string]bool{}
		if scene != nil {
			for _, name := range scene.Townsfolk {
				names[name] = true
			}
		}
		paintChoices(choices, names, cmd.question() == &cmd.speech)
	}
	return choices, scene, err
}

func (s townSession) menuNow(cmd townCommand) ([]menuChoice, *simulation.Scene, error) {
	var choices []menuChoice
	leads := menuChoice{label: leadsCommand, value: leadsCommand}
	if question := cmd.question(); question != nil {
		groups := map[string]int{} // Where each submenu sits in the menu (talk_groups.go).
		numbers, _ := question.numbers()
		for i, option := range question.options {
			n := strconv.Itoa(numbers[i])
			c := menuChoice{label: n + ". " + option.label, value: n}
			if option.flip {
				c.back, c.stay = n+flipBack, true
			}
			if !question.folds(i) {
				choices = append(choices, c)
				continue
			}
			top := topGroup(option.group)
			at, ok := groups[top]
			if !ok {
				at = len(choices)
				groups[top] = at
				choices = append(choices, menuChoice{label: top})
			}
			choices[at].items = nestLine(choices[at].items, strings.Split(option.group, simulation.GroupStep)[1:], c)
		}
		if question == &cmd.speech && cmd.Action == simulation.ActionAskTable && s.available != nil {
			options, err := s.available()
			if err != nil {
				return nil, nil, err
			}
			var people []menuChoice
			for _, c := range talkMenu(options)[0].items {
				if strings.HasPrefix(c.value, "talk to the ") && c.value != "talk to the group" {
					people = append(people, c)
				}
			}
			if len(people) > 0 {
				choices = append(choices, opens("Talk to one person", "leave the group for their full conversation choices", people))
			}
		} else if question == &cmd.speech && question.repeatNumber == 0 {
			leads.label = "See who else you could ask" // Not a line to say.
			choices = append(choices, leads)
		}
		return append(choices, s.endOf(&cmd, question)), nil, nil
	}
	scene, err := s.observe()
	if err != nil {
		return nil, nil, err
	}
	if s.day.playing() && s.day.blocks[0] == simulation.BlockWork {
		if town := sessionTown(s); town != nil {
			return []menuChoice{{label: "Pause automatic work" + noteMark + "take control now, then choose Carry on to resume", value: "pause shift", shiftTitle: s.clock.words(s.day.shiftTitle(town, scene))}}, &scene, nil
		}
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
					choices = append(choices, menuChoice{label: line.Label, value: line.Say})
				}
				return choices, &scene, nil
			}
		}
	}
	var more []menuChoice
	for _, c := range []menuChoice{{label: "calendar", value: "calendar"}, {label: peopleCommand, value: peopleCommand},
		{label: "accounts", value: "accounts"}, leads, {label: firstSightingsCommand, value: firstSightingsCommand}, {label: lastSightingsCommand, value: lastSightingsCommand},
		{label: "help", value: "help"}, {label: "quit", value: "quit"}} {
		c.label = noted(c.label, scene.WorkBench) // Only the label: choosing sends the bare command.
		more = append(more, c)
	}
	menu := s.mainMenu(scene, options, more)
	if games := gameMenu(sessionTown(s), s.player); len(games) > 0 {
		// At a card table, the hand comes first and the rest stays a step away.
		choices = append(games, opens("Everything else", "leave the cards for a moment", menu))
	} else {
		choices = menu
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
		who = "the group"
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

func joinGroupChoice() menuChoice {
	return explained("Join the group", "talk to the group", "choose what to say to everyone nearby")
}

func groupTalkChoice() menuChoice {
	return explained("Talk to the group", "talk to the group", "join in or start a conversation with everyone nearby")
}

func listenChoice() menuChoice {
	return explained("Listen", "listen", "footsteps, voices, whatever is in earshot")
}

// talkMenu is who there is to talk to now, a nearby group among them, and
// listening. They used to be found only under each person's name and deep in
// “Your time…” (owner's playtest, 19 December 2026).
func talkMenu(options []simulation.ActionOption) []menuChoice {
	var talk, listen []menuChoice
	for _, o := range options {
		switch o.Action {
		case simulation.ActionAskTable:
			talk = append([]menuChoice{groupTalkChoice()}, talk...)
		case simulation.ActionSpeak:
			value := "talk to the " + o.Args.Target // The lines themselves come once the talk is open.
			if !slices.ContainsFunc(talk, func(c menuChoice) bool { return c.value == value }) {
				talk = append(talk, menuChoice{label: o.Args.Target, value: value})
			}
		case simulation.ActionListen:
			listen = []menuChoice{listenChoice()}
			listen[0].quick = true
		}
	}
	note := "the people close enough to hear you"
	if len(talk) == 0 {
		note = "nobody is close enough just now"
	}
	if len(talk) == 0 {
		talk = []menuChoice{howTo("talking")} // Never an empty list.
	}
	people := opens("People", note, talk)
	people.quick = true
	return append([]menuChoice{people}, listen...)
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

// The page and the keyboard editor render their own labels outside the
// transcript writer. The command is named the same way, since it is printed
// as if typed: “talk to Ana Kim”, not “talk to the Ana Kim”.
func nameMenu(choices []menuChoice, names *strings.Replacer) {
	for i := range choices {
		choices[i].label = names.Replace(choices[i].label)
		choices[i].value = names.Replace(choices[i].value)
		choices[i].sure = names.Replace(choices[i].sure)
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
	items := make([]view.MenuItem, 0, len(choices))
	for _, c := range choices {
		if c.terminalOnly {
			continue
		}
		item := view.MenuItem{Ink: c.ink, ShiftTitle: c.shiftTitle, Reminder: c.reminder, Label: c.label, Value: c.value, Ask: c.ask, Act: c.act, Ends: c.ends, Quick: c.quick, Of: c.of, Sure: c.sure, Stay: c.stay, Back: c.back}
		if c.items != nil {
			item.Items = asMenuItems(c.items)
		}
		items = append(items, item)
	}
	return items
}

// observationMenu uses the same tags as the two printed lists. A place
// number belongs to travel and a person number belongs to the local map.
func observationMenu(scene simulation.Scene, options []simulation.ActionOption) []menuChoice {
	if scene.TownMap == nil {
		return lookCloser(scene, options)
	}
	return append([]menuChoice{townMapMenu()}, lookCloser(scene, options)...)
}

func townMapMenu() menuChoice {
	choice := opens("Town map", "the streets, and the places you've been", []menuChoice{
		explained("Read the town map in words", mapInWords, "each street and what you know on it"),
		explained("See it drawn", "town map", "the map, drawn in the terminal")})
	choice.terminalOnly = true
	return choice
}

// lookCloser is studying one person or thing, if there's any to.
func lookCloser(scene simulation.Scene, options []simulation.ActionOption) (items []menuChoice) {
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
		items = append(items, opens("Look closer", "study one person or thing: it takes a moment", closer))
	}
	return items
}

// nestLine puts a line in the submenu its path names, inside items, making
// each submenu on the way the first time it's met (talk_groups.go).
func nestLine(items []menuChoice, path []string, c menuChoice) []menuChoice {
	if len(path) == 0 {
		return append(items, c)
	}
	at := slices.IndexFunc(items, func(i menuChoice) bool { return i.value == "" && i.label == path[0] })
	if at < 0 {
		at = len(items)
		items = append(items, menuChoice{label: path[0]})
	}
	items[at].items = nestLine(items[at].items, path[1:], c)
	return items
}
