// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"github.com/dgang0404/slop-town/internal/simulation"
	"testing"
)

func TestObservationMenu(t *testing.T) {
	var scene simulation.Scene
	scene.People = []simulation.MapTag{{Tag: "2", Name: "River", State: "sitting"}}
	scene.TownMap = &simulation.TownMap{Streets: []simulation.MapStreet{{Name: "Hill", Places: []simulation.MapPlace{{Tag: "2", Name: "the inn"}}}}}
	options := []simulation.ActionOption{{Action: simulation.ActionExamine, Args: simulation.ActionArgs{Target: "painted door"}}, {Action: simulation.ActionExamine, Args: simulation.ActionArgs{Target: "River"}}}
	m := observationMenu(scene, options)
	if len(m) != 2 || len(m[0].items) != 2 || m[0].items[0].value != mapInWords || m[0].items[1].value != "town map" || len(m[1].items) != 2 || m[1].items[0].value != "examine 2" || m[1].items[1].value != "examine the painted door" {
		t.Fatalf("%+v", m)
	}
	scene.FastTravel = true
	scene.TownMap.Streets[0].Places = append(scene.TownMap.Streets[0].Places, simulation.MapPlace{Ref: "home", Tag: "1", Name: "home: your apartment"})
	if m = goMenu(scene, nil, options, nil); len(m) != 2 || m[0].value != "go into the inn" || m[1].value != "travel to 2" {
		t.Fatalf("%+v", m)
	}
	if got := observationMenu(simulation.Scene{}, nil); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestExamineSharedNumber(t *testing.T) {
	var scene simulation.Scene
	scene.People = []simulation.MapTag{{Tag: "2", Name: "River", Ref: "a"}, {Tag: "2", Name: "Birch", Ref: "b", State: "sitting"}, {Tag: "3", Name: "Lee", Ref: "c"}}
	var options []simulation.ActionOption
	for _, p := range scene.People {
		options = append(options, simulation.ActionOption{Action: simulation.ActionExamine, Args: simulation.ActionArgs{Target: p.Name}})
	}
	m := observationMenu(scene, options)
	if len(m) != 1 || m[0].items[1].value != "examine Birch" {
		t.Fatal(m)
	}
	s := townSession{}
	cmd, ok := s.examineNumber("examine 2", &scene)
	n := cmd.question()
	if !ok || n == nil || len(n.options) != 2 || n.options[1].ref != "b" || n.options[1].label != "Birch, sitting" {
		t.Fatal(n)
	}
	single, ok := s.examineNumber("examine 3", &scene)
	if !ok || single.question() != nil || single.proposal().Args.Target != "c" {
		t.Fatal(single)
	}
}

func TestPlayKeepsUsefulLookAndTravelChoices(t *testing.T) {
	var scene simulation.Scene
	scene.TownMap = &simulation.TownMap{Streets: []simulation.MapStreet{{Places: []simulation.MapPlace{
		{Tag: "1", Name: "the inn", Here: true}, {Tag: "2", Name: "the bank"}, {Tag: "3", Name: "the florist"},
	}}}}
	scene.FastTravel = true
	options := []simulation.ActionOption{{Action: simulation.ActionSearch}, {Action: simulation.ActionBugs}, {Action: simulation.ActionListen}, {Action: simulation.ActionHike}}
	s := townSession{}
	tree := s.mainMenu(scene, options, nil)
	seen := map[string]bool{}
	for _, parent := range asMenuItems(tree) {
		for _, c := range parent.Items {
			if c.Value == "search" || len(c.Items) > 0 && c.Items[0].Value == mapInWords {
				t.Fatal("terminal shortcut in Play", c.Label)
			}
			seen[c.Value] = c.Stay
			if len(c.Items) > 0 && c.Items[0].Value == "travel to 2" {
				if len(c.Items) != 2 || c.Items[1].Value != "travel to 3" {
					t.Fatal(c.Items)
				}
				seen["travel"] = true
			}
		}
	}
	if !seen["look"] || !seen["listen"] || !seen["look for bugs"] || !seen["travel"] {
		t.Fatal(seen)
	}
}
