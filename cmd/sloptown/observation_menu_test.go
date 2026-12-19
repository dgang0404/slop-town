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
	if len(m) != 2 || m[0].value != "town map" || len(m[0].items) != 0 || len(m[1].items) != 2 || m[1].items[0].value != "examine 2" || m[1].items[1].value != "examine the painted door" {
		t.Fatalf("%+v", m)
	}
	scene.FastTravel = true
	m = observationMenu(scene, options)
	if len(m[0].items) != 2 || m[0].items[0].value != "town map" || m[0].items[1].value != "travel to 2" {
		t.Fatalf("%+v", m)
	}
	if got := observationMenu(simulation.Scene{}, nil); len(got) != 0 {
		t.Fatal(got)
	}
}
