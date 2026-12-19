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
	menu := talkMenu(simulation.Scene{}, []simulation.ActionOption{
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
		said = append(said, c.label+"="+c.value)
	}
	if !slices.Equal(said, []string{"Everyone at the table=talk to the table", "Ana Kim=talk to the Ana Kim"}) {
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
		c, err := measureSetup(n).NewCoordinator(scope, int64(n))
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
			if have["look"] { // Not in the middle of a game or a job, which has a menu of its own.
				names := personNames(scene.Townsfolk)
				for _, o := range options {
					kinds[o.Action] = true
					if command := names.Replace(sceneCommand(o, *scene)); !have[command] {
						t.Errorf("town %d, turn %d: %q is allowed, and isn't in the menu", n, turn, command)
					}
				}
			}
			p := simulation.Proposal{Scope: scope, Version: 1, RequestID: strconv.Itoa(turn), Action: simulation.ActionWait}
			switch {
			case turn == 1:
				p.Action = simulation.ActionGoOut
			case turn > 1 && turn%3 != 0:
				p.Action = simulation.ActionMove
				p.Args.Direction = []simulation.Direction{simulation.North, simulation.East, simulation.South, simulation.West}[turn/8%4]
			}
			c.Submit(player, p) // A step into a wall is refused, and the next one tried.
		}
	}
	t.Log(len(kinds), "kinds of action")
}
