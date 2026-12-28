// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"
	"strings"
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
	visit(append(s.personalMenu(scene, opts), s.waitMenu(scene, opts)...))
	for _, want := range []string{"drop the green pen", "tasks", "mentor", "keep waiting", "wait until noon", "autoplay on", "animations off", "narration brief", "key", "difficulty"} {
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
	visit(append(s.personalMenu(scene, opts), s.waitMenu(scene, opts)...))
	if slices.Contains(commands, "keep waiting") || !slices.Contains(commands, "autoplay off") || !slices.Contains(commands, "animations on") || !slices.Contains(commands, "hobbies") {
		t.Fatal(commands)
	}
}

// Settings opens to a few groups, each with its note, none empty, and each
// setting in its group (owner, 24 December 2026: "it has gotten kind of big").
func TestSettingsComeInGroups(t *testing.T) {
	var scene simulation.Scene
	scene.Clock = "5:00"
	s := townSession{narrator: &turnNarrator{style: "story"}, clock: &clockSetting{}, tips: &tipSwitch{}}
	var settings menuChoice
	for _, c := range s.personalMenu(scene, nil) {
		if strings.HasPrefix(c.label, "Settings…") {
			settings = c
		}
	}
	want := map[string][]string{"The game": {"difficulty", "key"}, "How turns are told": {"narration brief"}, "The look of the page": {"animations on"}, "Playing": {"autoplay on", "clock 12", "tips off"}}
	if len(settings.items) != len(want) {
		t.Fatal("settings in", len(settings.items), "groups:", settings.items)
	}
	for _, g := range settings.items {
		name := strings.SplitN(g.label, "…", 2)[0]
		if !strings.Contains(g.label, noteMark) || len(g.items) == 0 {
			t.Fatal("a group with no note, or nothing in it:", g.label)
		}
		for _, value := range want[name] {
			if !slices.ContainsFunc(g.items, func(c menuChoice) bool { return c.value == value }) {
				t.Fatal(value, "isn't under", name)
			}
		}
		for _, c := range g.items {
			if !c.stay && c.items == nil {
				t.Fatal("a setting that closes the menu:", c.label)
			}
		}
	}
}
