// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dgang0404/slop-town/internal/content"
	"github.com/dgang0404/slop-town/internal/simulation"
	"github.com/dgang0404/slop-town/internal/view"
)

func TestActByNumberAndByName(t *testing.T) {
	var scene simulation.Scene
	scene.ObserverID = "player"
	scene.Townsfolk = []string{"River"}
	scene.Targets = []simulation.ObservedTarget{{Ref: "p", Name: "River"}, {Ref: "d", Name: "painted door"}}
	scene.People = []simulation.MapTag{{Ref: "p", Name: "River", Tag: "2"}}
	scene.Details = map[string]simulation.VisibleDetail{"d": {Cell: simulation.CellPosition{X: 4}}}
	opts := []simulation.ActionOption{
		{Action: simulation.ActionExamine, Args: simulation.ActionArgs{Target: "River"}},
		{Action: simulation.ActionApproach, Args: simulation.ActionArgs{Target: "painted door"}},
		{Action: "custom", Args: simulation.ActionArgs{Target: "River"}},
	}
	s := townSession{observe: func() (simulation.Scene, error) { return scene, nil }, available: func() ([]simulation.ActionOption, error) { return opts, nil }}
	var out strings.Builder
	p, err := s.openAct("act 2", &out)
	if err != nil || strings.Contains(out.String(), "the River") || !strings.Contains(out.String(), "custom") || strings.Contains(out.String(), "painted") {
		t.Fatal(err, out.String())
	}
	if cmd, seen := p.choose("1", io.Discard); !strings.HasPrefix(cmd, "examine ") || seen == nil || p.scene != nil {
		t.Fatal(cmd)
	}
	p, err = s.openAct("act", &out)
	if err != nil || len(p.levels[0]) != 3 || !strings.HasPrefix(p.levels[0][0].value, "examine ") {
		t.Fatal(err, p)
	}
	for _, n := range []string{"3", "1", "back", "cancel"} {
		if cmd, _ := p.choose(n, io.Discard); cmd != "" {
			t.Fatal("menu spent a turn", cmd)
		}
	}
	if p.scene != nil {
		t.Fatal("still open")
	}
	scene.Details["p"] = simulation.VisibleDetail{Cell: simulation.CellPosition{X: 3}}
	if got := actMenu(scene, nil, opts, ""); len(got) != 2 || !strings.HasPrefix(got[0].label, "People further off…") || !strings.HasPrefix(got[0].items[0].label, "2 · River") {
		t.Fatal(got)
	}
}

func TestActButtonsCoverMenu(t *testing.T) {
	pack, err := content.Compose([]string{filepath.Join("..", "..", "content", "example-lists")})
	if err != nil {
		t.Fatal(err)
	}
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	const player = "town/player"
	for _, n := range []int{7, 11, 15} {
		setup := measureSetup(n)
		if n == 11 {
			setup.Content = pack
		}
		c, err := setup.NewCoordinator(scope, int64(n))
		if err != nil {
			t.Fatal(err)
		}
		s := townSession{player: player, narrator: &turnNarrator{}, liveTown: c.Town,
			observe: func() (simulation.Scene, error) { return c.Scene(player) }, available: func() ([]simulation.ActionOption, error) { return c.AvailableActions(player) }}
		check := func(cmd townCommand) {
			t.Helper()
			tree, scene, err := s.menu(cmd)
			if err != nil {
				t.Fatal(err)
			}
			if scene != nil && n == 11 && len(scene.Mods) == 0 {
				t.Fatal("missing pack")
			}
			var terminal, buttons []string
			var collect func([]menuChoice)
			collect = func(list []menuChoice) {
				for _, item := range list {
					if len(item.items) > 0 {
						collect(item.items)
					} else {
						switch item.value {
						case "search", "town map", mapInWords: // Terminal shortcuts omitted from Play.
						default:
							terminal = append(terminal, item.value)
						}
					}
				}
			}
			collect(tree)
			var visit func([]view.MenuItem)
			visit = func(list []view.MenuItem) {
				for _, item := range list {
					if len(item.Items) > 0 {
						visit(item.Items)
					} else if item.Value != "" {
						buttons = append(buttons, item.Value)
					}
				}
			}
			items := menuItems(func() ([]menuChoice, *simulation.Scene, error) { return tree, scene, nil })
			if scene != nil && len(scene.Targets) > 0 && !items[0].Act {
				t.Fatal("Act missing from first position")
			}
			visit(items)
			if len(terminal) == 0 || !slices.Equal(terminal, buttons) {
				t.Fatal(n, terminal, buttons)
			}
		}
		check(townCommand{})
		result := c.Submit(player, simulation.Proposal{Version: 1, Scope: scope, RequestID: "outside", Action: simulation.ActionGoOut})
		if result.Status != "accepted" {
			t.Fatal(result.Message)
		}
		check(townCommand{})
		check(townCommand{speech: promptChoice{options: []promptOption{{label: "Hello"}, {label: "Goodbye"}}}})
	}
}

func TestBuildingFromHomeOnHard(t *testing.T) {
	pack, err := content.Compose([]string{filepath.Join("..", "..", "content", "building")})
	if err != nil {
		t.Fatal(err)
	}
	setup := measureSetup(10)
	setup.Content, setup.Difficulty = pack, simulation.Hard
	scope := simulation.Scope{WorldID: "town", TimelineID: "main"}
	c, err := setup.NewCoordinator(scope, 42)
	if err != nil {
		t.Fatal(err)
	}
	const player = "town/player"
	scene, err := c.Scene(player)
	if err != nil {
		t.Fatal(err)
	}
	town := c.Town()
	options, err := c.AvailableActions(player)
	if err != nil {
		t.Fatal(err)
	}
	items := buildingMenu(scene, town, options, nil)
	if len(items) == 0 || !strings.HasPrefix(items[0].value, "wait until ") {
		t.Fatal(items)
	}
	options, err = town.AvailableActionsAt(scope, player, 5*60)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range options {
		if o.Action == simulation.ActionGoInto && o.Args.Target == town.Council.Hall {
			return
		}
	}
	t.Fatal("no way to visit the open hall from home")
}
