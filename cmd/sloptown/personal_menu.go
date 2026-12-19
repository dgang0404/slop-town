// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"slices"

	"github.com/dgang0404/slop-town/internal/simulation"
)

// These shortcuts send the same commands as typing. Looking through them
// never uses up a stopped wait or changes the player's preferences.
func (s townSession) personalMenu(scene simulation.Scene, options []simulation.ActionOption) []menuChoice {
	me := []menuChoice{
		{label: "My shift", value: "shift"},
		{label: "My tasks", value: "tasks"},
		{label: "My mentor", value: "mentor"},
		{label: "Places I’ve visited", value: "places"},
	}
	if len(scene.Hobbies) > 0 {
		me = append(me, menuChoice{label: "My hobbies", value: "hobbies"})
	}
	if scene.Purse != "" {
		me = append(me, menuChoice{label: "Count money", value: "count money"})
	}

	// A carried item may have the same name as one on the ground.
	held := scene
	held.Targets = nil
	for _, t := range scene.Targets {
		if scene.ObserverID != "" && scene.Details[t.Ref].Holder == scene.ObserverID {
			held.Targets = append(held.Targets, t)
		}
	}
	if len(held.Targets) > 0 {
		var items []menuChoice
		for _, t := range held.LocalActions(nil, options) {
			var actions []menuChoice
			for _, o := range t.Options {
				cmd := sceneCommand(o, scene)
				actions = append(actions, menuChoice{label: cmd, value: cmd})
			}
			items = append(items, menuChoice{label: t.Name + "…", items: actions})
		}
		if len(items) > 0 {
			me = append(me, menuChoice{label: "What I’m carrying…", items: items})
		}
	}
	out := []menuChoice{{label: "My day…", items: me}}
	if scene.Clock != "" && slices.ContainsFunc(options, func(o simulation.ActionOption) bool { return o.Action == simulation.ActionWait }) {
		var waits []menuChoice
		if s.waits != nil && s.waits.ok {
			waits = append(waits, menuChoice{label: "Keep waiting", value: "keep waiting"})
		}
		waits = append(waits, menuChoice{label: "Wait an hour", value: "wait an hour"})
		for _, when := range []string{"early morning", "morning", "noon", "afternoon", "evening", "late evening", "night"} {
			waits = append(waits, menuChoice{label: "Wait until " + when, value: "wait until " + when})
		}
		for _, minutes := range []string{"5", "10", "15", "30", "45"} {
			waits = append(waits, menuChoice{label: "Wait " + minutes + " minutes", value: "wait " + minutes})
		}
		waits = append(waits, menuChoice{label: "Wait another number of minutes…", value: "wait ", ask: "How many minutes"})
		out = append(out, menuChoice{label: "Wait longer…", items: waits})
	}
	settings := []menuChoice{{label: "Difficulty and saving", value: "difficulty"}, {label: "Map key", value: "key"}}
	if n := s.narrator; n != nil {
		narration := menuChoice{label: "Use story narration", value: "narration story"}
		if n.style == "story" {
			narration = menuChoice{label: "Use brief narration", value: "narration brief"}
		}
		autoplay := menuChoice{label: "Let my character play cards", value: "autoplay on"}
		if n.autoplay {
			autoplay = menuChoice{label: "Play cards myself", value: "autoplay off"}
		}
		animate := menuChoice{label: "Turn animations on", value: "animations on"}
		if n.animate {
			animate = menuChoice{label: "Turn animations off", value: "animations off"}
		}
		settings = append(settings, narration, autoplay, animate)
	}
	settings = append(settings, fontMenu(s.web != nil)...)
	if s.mouse != nil && (s.web != nil || s.screen != nil) {
		m := menuChoice{label: "Turn the mouse on", value: "mouse on"}
		if s.mouse.terminal || s.mouse.page && s.screen == nil {
			m = menuChoice{label: "Turn the mouse off", value: "mouse off"}
		}
		settings = append(settings, m)
		if s.mouse.page && !s.mouse.terminal && s.screen != nil {
			settings = append(settings, menuChoice{label: "Turn the page's mouse off", value: "mouse off"})
		}
	}
	if town := sessionTown(s); town != nil && town.CloseCompanyOn() {
		evenings := menuChoice{label: "Have private evenings told in full", value: "scenes full"}
		if town.ScenesFull {
			evenings = menuChoice{label: "Have private evenings cut away", value: "scenes cut"}
		}
		settings = append(settings, evenings)
	}
	return append(out, menuChoice{label: "Settings…", items: settings})
}
