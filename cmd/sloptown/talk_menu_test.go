// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// Talking, to one person or a table, and listening have places of their own
// in the menu the terminal and the page share (owner's playtest, 19 December 2026).
func TestTalkAndListenAreEasyToFind(t *testing.T) {
	menu := talkMenu([]simulation.ActionOption{
		{Action: simulation.ActionSpeak, Args: simulation.ActionArgs{Target: "Ana Kim"}},
		{Action: simulation.ActionSpeak, Args: simulation.ActionArgs{Target: "Ana Kim", Speech: simulation.AskPhoneNumber}},
		{Action: simulation.ActionAskTable},
		{Action: simulation.ActionListen},
	})
	if len(menu) != 2 || !menu[0].quick || !menu[1].quick || menu[1].value != "listen" {
		t.Fatal(menu)
	}
	var said []string
	for _, c := range menu[0].items {
		label, _, _ := strings.Cut(c.label, noteMark)
		said = append(said, label+"="+c.value)
	}
	if !slices.Equal(said, []string{"Talk to the group=talk to the group", "Ana Kim=talk to the Ana Kim"}) {
		t.Fatal(said)
	}
	nameMenu(menu, personNames([]string{"Ana Kim"}))
	if got := menu[0].items[1].value; got != "talk to Ana Kim" {
		t.Fatal(got)
	}
}

// The end of a question says which question it ends, for the page's heading.
func TestTheEndOfAQuestionNamesIt(t *testing.T) {
	two := []promptOption{{label: "Hello."}, {label: "Goodbye."}}
	talk := townCommand{target: promptChoice{phrase: "ana"}, speech: promptChoice{phrase: "what to say", options: two}}
	talk.Action = simulation.ActionSpeak
	which := townCommand{target: promptChoice{phrase: "steak egg", options: two}}
	for want, cmd := range map[string]townCommand{"Talking with ana": talk, "Which steak egg do you mean?": which} {
		choices, _, err := townSession{}.menu(cmd)
		if err != nil {
			t.Fatal(err)
		}
		if last := choices[len(choices)-1]; last.ends != want || last.value != "cancel" {
			t.Fatal(last)
		}
	}
	for _, line := range []string{"bye", "cancel", "end conversation", "stop talking"} {
		if !endsTalk(line) {
			t.Error(line, "doesn't end a conversation")
		}
	}
}

// A turn on the page ends what the terminal was asking before it is played,
// and what came of it is told to the terminal after.
func TestAPageTurnReachesTheTerminal(t *testing.T) {
	var order []string
	web := &mapOutput{Terminal: view.NewTerminal(), physical: &bytes.Buffer{}}
	web.turning = func() { order = append(order, "turning") }
	web.turned = func(r simulation.Result) { order = append(order, "turned "+r.TalkWith) }
	src := mapSource{web: web, out: &bytes.Buffer{}, turns: new(int64), read: &mapRead{}, act: func(townCommand) (simulation.Result, error) {
		order = append(order, "act")
		return simulation.Result{Status: "accepted", TalkWith: "ana"}, nil
	}}
	src.Submit(simulation.Proposal{Action: simulation.ActionMove}, "walk north")
	if got := strings.Join(order, ", "); got != "turning, act, turned ana" {
		t.Fatal(got)
	}
}

// Whatever the game allows now can be found in the menu: nothing is left for
// the player to guess by typing.
func TestTheMenuHoldsEveryAction(t *testing.T) {
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	kinds := map[simulation.ActionKind]bool{}
	for _, n := range []int{7, 11, 15} {
		setup := measureSetup(n)
		setup.Difficulty = simulation.Easy // Where every command carries its note.
		c, err := setup.NewCoordinator(scope, int64(n))
		if err != nil {
			t.Fatal(err)
		}
		s := townSession{player: player, narrator: &turnNarrator{}, liveTown: c.Town,
			observe: func() (simulation.Scene, error) { return c.Scene(player) }, available: func() ([]simulation.ActionOption, error) { return c.AvailableActions(player) }}
		for turn := range 60 {
			tree, scene, err := s.menu(townCommand{})
			if err != nil {
				t.Fatal(err)
			}
			have := map[string]bool{}
			var collect func([]menuChoice)
			collect = func(list []menuChoice) {
				for _, item := range list {
					have[item.value] = true
					collect(item.items)
				}
			}
			collect(tree)
			options, err := c.AvailableActions(player)
			if err != nil {
				t.Fatal(err)
			}
			if have["look"] && scene.Difficulty == simulation.Easy {
				var bare func(string, []menuChoice)
				bare = func(in string, list []menuChoice) {
					for _, item := range list {
						named := in != "" && !strings.HasPrefix(in, "Settings") && !strings.HasPrefix(item.value, "wait ") // A name, a font or a length of time explains itself.
						if item.items == nil && named && !strings.Contains(item.label, noteMark) && !strings.HasPrefix(item.value, "talk to ") && !strings.HasPrefix(item.value, "examine ") && !strings.HasPrefix(item.value, "accuse ") && !strings.Contains(item.label, " hour") && item.ask == "" {
							t.Errorf("%q, in %q, has no explanation", item.label, in)
						}
						if in == "" && !strings.Contains(item.label, noteMark) {
							t.Errorf("%q has no explanation", item.label)
						}
						next := in
						if next == "" {
							next = item.label
						}
						bare(next, item.items)
					}
				}
				bare("", tree)
				for _, want := range []string{"shift", "how to play working", "how to play games", "how to play talking", "how to play starting"} {
					if !have[want] {
						t.Errorf("town %d, turn %d: no %q", n, turn, want)
					}
				}
			}
			if have["look"] { // Not in the middle of a game or a job, which has a menu of its own.
				names := personNames(scene.Townsfolk)
				for _, o := range options {
					kinds[o.Action] = true
					command := names.Replace(sceneCommand(o, *scene))
					if command == "go out to the street" && have["go out"] {
						continue // From a shop or home they're the same, and the menu has one (main_menu.go).
					}
					if !have[command] {
						t.Errorf("town %d, turn %d: %q is allowed, and isn't in the menu", n, turn, command)
					}
				}
			}
			p := simulation.Proposal{Scope: scope, Version: 1, RequestID: strconv.Itoa(turn), Action: simulation.ActionWait}
			switch {
			case turn == 1 || turn == 2: // Down the stairs first, in some homes.
				p.Action = simulation.ActionGoOut
			case turn > 2 && turn%3 != 0:
				p.Action = simulation.ActionMove
				p.Args.Direction = []simulation.Direction{simulation.North, simulation.East, simulation.South, simulation.West}[turn/8%4]
			}
			c.Submit(player, p) // A step into a wall is refused, and the next one tried.
		}
	}
	t.Log(len(kinds), "kinds of action")
}

// The player's job is in the menu from the first morning: outside, then the walk.
func TestTheMenuLeadsToWork(t *testing.T) {
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	c, err := measureSetup(7).NewCoordinator(scope, 7)
	if err != nil {
		t.Fatal(err)
	}
	for turn, want := range []string{"go out", "go to work"} {
		scene, err := c.Scene(player)
		if err != nil {
			t.Fatal(err)
		}
		options, err := c.AvailableActions(player)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := toWork(scene, c.Town(), options)
		if !ok || got.value != want {
			t.Fatal(turn, got, ok)
		}
		action, args, err := parseTownAction(strings.Fields(got.value))
		if err != nil {
			t.Fatal(err)
		}
		for step := range 60 { // A walk takes several turns.
			r := c.Submit(player, simulation.Proposal{Scope: scope, Version: 1, RequestID: got.value + strconv.Itoa(step), Action: action, Args: args})
			if r.Status != "accepted" {
				t.Fatal(got.value, r)
			}
			now, err := c.Scene(player)
			if err != nil {
				t.Fatal(err)
			}
			if _, there := c.Town().WorkPlace(now); there || got.value == "go out" {
				break
			}
		}
	}
	if scene, _ := c.Scene(player); true {
		if place, there := c.Town().WorkPlace(scene); !there {
			t.Fatal("not at", place)
		}
	}
}

// Every answer is there, and nothing else is taken for one.
func TestHowToPlay(t *testing.T) {
	for _, h := range howToSubjects {
		if got, ok := howToAnswer("how to play " + h.key); !ok || !strings.Contains(got, h.answer) || !freeAction("how to play "+h.key) {
			t.Error(h.key, got)
		}
	}
	if got, ok := howToAnswer("how to play"); !ok || !strings.Contains(got, "how to play working") {
		t.Error(got)
	}
	if _, ok := howToAnswer("how are you"); ok {
		t.Error("not a question about playing")
	}
}

func TestFreeTimeOnHard(t *testing.T) {
	setup := measureSetup(7)
	setup.Difficulty = simulation.Hard
	c, err := setup.NewCoordinator(simulation.Scope{WorldID: "town", TimelineID: "main"}, 7)
	if err != nil {
		t.Fatal(err)
	}
	scene, err := c.Scene("town/player")
	if err != nil {
		t.Fatal(err)
	}
	s := townSession{player: scene.ObserverID, narrator: &turnNarrator{}, liveTown: c.Town}
	options := []simulation.ActionOption{
		{Action: simulation.ActionEnterRing},
		{Action: simulation.ActionCouncil, Args: simulation.ActionArgs{Body: "plan"}},
		{Action: simulation.ActionBuild, Args: simulation.ActionArgs{Body: "auto"}},
	}
	var have []string
	for _, item := range s.mainMenu(scene, options, nil) {
		if !strings.HasPrefix(item.label, "Free time") {
			continue
		}
		for _, choice := range item.items {
			have = append(have, choice.value)
			if strings.HasPrefix(choice.label, "Building") {
				for _, child := range choice.items {
					have = append(have, child.value)
				}
			}
		}
	}
	for _, want := range []string{"how to play free time", "put my name down", "council plan", "build auto"} {
		if !slices.Contains(have, want) {
			t.Errorf("missing %q in %v", want, have)
		}
	}
}

func TestNearbyGroupChoices(t *testing.T) {
	options := []simulation.ActionOption{{Action: simulation.ActionListen}, {Action: simulation.ActionAskTable}}
	choices := actMenu(simulation.Scene{}, nil, options, "")
	if len(choices) != 2 || choices[0].value != "talk to the group" || choices[1].value != "listen" {
		t.Fatal(choices)
	}
	if got := actMenu(simulation.Scene{}, nil, options[:1], ""); len(got) != 0 {
		t.Fatal("offered a group without anyone nearby", got)
	}
}
