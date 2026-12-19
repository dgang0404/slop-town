// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"testing"

	"github.com/dgang0404/slop-town/internal/simulation"
)

func TestPersonalMenu(t *testing.T) {
	var scene simulation.Scene
	scene.Clock = "5:00"
	scene.ObserverID = "player"
	scene.Targets = []simulation.ObservedTarget{{Ref: "pen", Name: "green pen"}, {Ref: "door", Name: "door"}}
	scene.Details = map[string]simulation.VisibleDetail{"pen": {Holder: scene.ObserverID}}
	opts := []simulation.ActionOption{
		{Action: simulation.ActionWait},
		{Action: simulation.ActionExamine, Args: simulation.ActionArgs{Target: "door"}},
		{Action: simulation.ActionDrop, Args: simulation.ActionArgs{Target: "green pen"}},
	}
	s := townSession{narrator: &turnNarrator{style: "story", animate: true}, waits: &waitLeft{ok: true}}
	var commands []string
	var visit func([]menuChoice)
	visit = func(items []menuChoice) {
		for _, item := range items {
			if len(item.items) > 0 {
				visit(item.items)
				continue
			}
			commands = append(commands, item.value)
		}
	}
	visit(s.personalMenu(scene, opts))
	for _, want := range []string{"drop the green pen", "shift", "tasks", "mentor", "keep waiting", "wait until noon", "autoplay on", "animations off", "narration brief", "key", "difficulty"} {
		if !slices.Contains(commands, want) {
			t.Fatal(want, commands)
		}
	}
	if !s.waits.ok || slices.Contains(commands, "examine the door") || slices.Contains(commands, "hobbies") {
		t.Fatal(commands)
	}
	s.waits.ok = false
	s.narrator.autoplay = true
	s.narrator.animate = false
	scene.Hobbies = []string{"dance"}
	commands = nil
	visit(s.personalMenu(scene, opts))
	if slices.Contains(commands, "keep waiting") || !slices.Contains(commands, "autoplay off") || !slices.Contains(commands, "animations on") || !slices.Contains(commands, "hobbies") {
		t.Fatal(commands)
	}
}
