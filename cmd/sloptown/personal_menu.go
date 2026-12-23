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
		explained("About me", "about me", "your name, how you look, and what you're like"),
		explained("My tasks", "tasks", "favours people have asked of you"),
		explained("My mentor", "mentor", "who can show you how things are done"),
		explained("Places I’ve visited", "places", "everywhere you have been into"),
	}
	if len(scene.Hobbies) > 0 {
		me = append(me, explained("My hobbies", "hobbies", "what you enjoy, and how it is going"))
	}
	if scene.Purse != "" {
		me = append(me, explained("Count money", "count money", "what you have on you"))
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
				actions = append(actions, menuChoice{label: noted(cmd, scene.Difficulty, scene.WorkBench), value: cmd})
			}
			items = append(items, menuChoice{label: t.Name + "…", items: actions})
		}
		if len(items) > 0 {
			me = append(me, opens("What I’m carrying", "use, read, eat or put down something you hold", items))
		}
	}
	out := []menuChoice{opens("My things", "tasks, money, hobbies and what you carry", me)}
	if scene.Clock != "" && slices.ContainsFunc(options, func(o simulation.ActionOption) bool { return o.Action == simulation.ActionWait }) {
		var waits []menuChoice
		if s.waits != nil && s.waits.ok {
			waits = append(waits, explained("Keep waiting", "keep waiting", "go on with the wait that stopped early"))
		}
		if s.waits != nil && s.waits.task != "" && !s.waits.game {
			waits = append(waits, explained("Carry on", "carry on", "go back to what you were doing"))
		}
		waits = append(waits, explained("Wait an hour", "wait an hour", "it stops early if someone wants you or something happens"))
		for _, when := range []string{"early morning", "morning", "noon", "afternoon", "evening", "late evening", "night"} {
			waits = append(waits, menuChoice{label: "Wait until " + when, value: "wait until " + when})
		}
		for _, minutes := range []string{"5", "10", "15", "30", "45"} {
			waits = append(waits, menuChoice{label: "Wait " + minutes + " minutes", value: "wait " + minutes})
		}
		waits = append(waits, menuChoice{label: "Wait until a time…" + noteMark + "you type it, such as 7pm", value: "wait until ", ask: "What time"})
		waits = append(waits, menuChoice{label: "Wait another number of minutes…" + noteMark + "you type how many", value: "wait ", ask: "How many minutes"})
		out = append(out, opens("Wait longer", "let minutes or hours go by; it stops if something happens", waits))
	}
	settings := []menuChoice{explained("Difficulty and saving", "difficulty", "the level you chose, and what it means"), explained("Map key", "key", "what the marks on the map stand for")}
	if creepAllowed(scene.Difficulty) {
		settings = append(settings, explained("The Creep Sheet", "creep sheet", "everything about everyone in town, on a page of its own"),
			explained("The Creep Sheet for who I can see", "creep sheet here", "the same, for the people in sight"))
	}
	if n := s.narrator; n != nil {
		narration := explained("Use story narration", "narration story", "each turn told as it would be in a book")
		if n.style == "story" {
			narration = explained("Use brief narration", "narration brief", "each turn told in short, plain lines")
		}
		autoplay := explained("Let my character play cards", "autoplay on", "they play every hand by their own skill, with no window")
		if n.autoplay {
			autoplay = explained("Play cards myself", "autoplay off", "a window shows the table, and you choose")
		}
		animate := explained("Turn animations on", "animations on", "the game window draws itself in")
		if n.animate {
			animate = explained("Turn animations off", "animations off", "the game window appears at once")
		}
		settings = append(settings, narration, autoplay, animate)
	}
	settings = append(settings, fontMenu(s.web != nil)...)
	if s.paints != nil {
		c := []menuChoice{explained("Turn colours on", "colours on", "names, speech and places each in their own colour")}
		if s.paints.on {
			c = []menuChoice{explained("What the colours mean", "colours", "a short list, in the terminal"), explained("Turn colours off", "colours off", "plain text in the terminal")}
		}
		settings = append(settings, c...)
	}
	if s.emojis != nil {
		c := explained("Turn emojis on", "emojis on", "beside a line, how it landed")
		if s.emojis.on {
			c = explained("Turn emojis off", "emojis off", "the words alone")
		}
		settings = append(settings, c)
	}
	settings = append(settings, resolutionMenu(), figureMenu())
	if s.braces != nil {
		c := explained("Show slotted words in {}", "slots on", "for developers: which words the game filled in")
		if s.braces.showing() {
			c = menuChoice{label: "Stop showing slotted words in {}", value: "slots off"}
		}
		settings = append(settings, c)
	}
	if s.mouse != nil && (s.web != nil || s.screen != nil) {
		m := explained("Turn the mouse on", "mouse on", "point at the map to see what's there, and click it")
		if s.mouse.terminal || s.mouse.page && s.screen == nil {
			m = explained("Turn the mouse off", "mouse off", "the map stops answering to pointing and clicking")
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
	if s.clock != nil {
		c := explained("Use the 12-hour clock", "clock 12", "times such as 7:05 pm, not 19:05")
		if s.clock.twelve {
			c = explained("Use the 24-hour clock", "clock 24", "military time")
		}
		settings = append(settings, c)
	}
	if s.tips != nil {
		c := explained("Hide the tips", "tips off", "these few words beside each choice, and the notes on the page's buttons")
		if s.tips.hidden() {
			c = menuChoice{label: "Show the tips", value: "tips on"}
		}
		settings = append(settings, c)
	}
	staying(settings)
	return append(out, opens("Settings", "text size, fonts, the clock, the mouse, tips, how turns are told", settings))
}

// aboutMe reports whether someone is asking who they are.
func aboutMe(line string) bool {
	switch line {
	case "about me", "who am i", "who am i?", "my name", "what's my name", "what's my name?":
		return true
	}
	return false
}
