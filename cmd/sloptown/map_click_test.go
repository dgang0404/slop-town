// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/eiannone/keyboard"

	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

// A click on the map opens the menu's own entry for what stands there, so
// everything on it has one, the only thing in reach and the player included.
func TestEverythingOnTheMapHasAMenu(t *testing.T) {
	const player = "town/player"
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	setup := measureSetup(30)
	setup.Difficulty = simulation.Easy
	c, err := setup.NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	s := townSession{player: player, narrator: &turnNarrator{}, liveTown: c.Town,
		observe: func() (simulation.Scene, error) { return c.Scene(player) }, available: func() ([]simulation.ActionOption, error) { return c.AvailableActions(player) }}
	clicked, home := 0, false
	for turn := range 40 {
		tree, scene, err := s.menu(townCommand{})
		if err != nil {
			t.Fatal(err)
		}
		about := map[string][]string{}
		var visit func([]menuChoice, string)
		visit = func(items []menuChoice, in string) {
			for _, i := range items {
				of := i.of
				if of == "" {
					of = in
				}
				if of != "" && i.items == nil {
					about[of] = append(about[of], i.value)
				}
				visit(i.items, of)
			}
		}
		visit(tree, "")
		squares, err := c.Squares(player)
		if err != nil {
			t.Fatal(err)
		}
		options, _ := c.AvailableActions(player)
		for _, look := range view.Looks(squares, scene.People, options) {
			if len(look.Things) == 0 {
				t.Error("nothing to click in", look.Text)
			}
			for _, thing := range look.Things {
				if clicked++; len(about[thing]) == 0 {
					t.Errorf("turn %d: a click on %q opens nothing", turn, thing)
				}
				home = home || strings.HasPrefix(thing, "door of your home") && slices.Contains(about[thing], "go home")
			}
		}
		p := simulation.Proposal{Scope: scope, Version: 1, RequestID: fmt.Sprint(turn), Action: simulation.ActionGoOut}
		if turn > 2 {
			p.Action = simulation.ActionMove
			p.Args.Direction = []simulation.Direction{simulation.South, simulation.West, simulation.North, simulation.East}[turn/6%4]
		}
		c.Submit(player, p)
	}
	if clicked < 40 || !home {
		t.Fatal(clicked, "clicks; the way in at your own door:", home)
	}
}

// A shop's door leads into that shop, and no other door does.
func TestGoingInByADoor(t *testing.T) {
	var scene simulation.Scene
	into := []simulation.ActionOption{{Action: simulation.ActionGoInto, Args: simulation.ActionArgs{Target: "fishmonger"}}, {Action: simulation.ActionGoInto, Args: simulation.ActionArgs{Target: "tea room"}}}
	for door, want := range map[string]string{"door of the fishmonger's": "go into the fishmonger", "door of the tea room": "go into the tea room", "door of the pub": "", "Osei door": ""} {
		if c, ok := throughDoor(door, scene, into); c.value != want || ok != (want != "") {
			t.Error(door, c)
		}
	}
}

// Attacking from a menu asks first, with no in front, and a fight that's on
// already doesn't ask again (owner, 20 December 2026).
func TestAttackingAsksFirst(t *testing.T) {
	var scene simulation.Scene
	scene.ObserverID = "me"
	scene.Townsfolk = []string{"River"}
	scene.Targets = []simulation.ObservedTarget{{Ref: "p", Name: "River"}}
	options := []simulation.ActionOption{{Action: simulation.ActionAttack, Args: simulation.ActionArgs{Target: "River"}}}
	s := townSession{observe: func() (simulation.Scene, error) { return scene, nil }, available: func() ([]simulation.ActionOption, error) { return options, nil }}
	var out strings.Builder
	p, err := s.openAct("act", &out)
	if err != nil {
		t.Fatal(err)
	}
	if cmd, _ := p.choose("1", &out); cmd != "" || !strings.Contains(out.String(), "Are you sure you want to attack River?\n1. No, don't attack River") {
		t.Fatal(cmd, out.String())
	}
	if cmd, _ := p.choose("1", io.Discard); cmd != "" || len(p.levels) != 1 {
		t.Fatal("no didn't go back:", cmd, len(p.levels))
	}
	p.choose("1", io.Discard)
	if cmd, _ := p.choose("2", io.Discard); cmd != "attack River" {
		t.Fatal(cmd)
	}
	// By arrow keys: Enter twice by mistake does nothing, and yes is a step away.
	list := func() ([]menuChoice, *simulation.Scene, error) { return actMenu(scene, nil, options, ""), &scene, nil }
	down, enter := keyboard.KeyEvent{Key: keyboard.KeyArrowDown}, keyboard.KeyEvent{Key: keyboard.KeyEnter}
	keys := make(chan keyboard.KeyEvent, 8)
	for _, k := range []keyboard.KeyEvent{down, enter, enter, enter, down, enter} {
		keys <- k
	}
	out.Reset()
	if cmd, _, err := keyLine(keys, &out, list, false); err != nil || cmd != "attack River" || strings.Count(out.String(), "Are you sure you want to attack") != 2 || len(keys) != 0 {
		t.Fatal(cmd, err, len(keys), out.String())
	}
	town := &simulation.Town{Fights: []simulation.Fight{{Attacker: "p", Victim: "me"}}}
	if items := actMenu(scene, town, options, ""); items[0].sure != "" || items[0].value != "attack River" {
		t.Fatal(items)
	}
	town.Fights[0].Victim = "someone"
	if items := actMenu(scene, town, options, ""); items[0].sure == "" {
		t.Fatal("someone else's fight", items)
	}
}
