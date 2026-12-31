// SPDX-License-Identifier: GPL-3.0-or-later
package main

import (
	"github.com/dgang0404/slop-town/internal/simulation"
)

// These shortcuts send the same commands as typing. Looking through them
// never uses up a stopped wait or changes the player's preferences.
func (s townSession) personalMenu(scene simulation.Scene, options []simulation.ActionOption) []menuChoice {
	details := []menuChoice{
		explained("My character", "about me", "your name, how you look, and what you're like"),
		explained("My mentor", "mentor", "who can show you how things are done"),
		explained("Places I’ve visited", "places", "everywhere you have been into"),
	}
	if len(scene.Hobbies) > 0 {
		details = append(details, explained("My hobbies", "hobbies", "what you enjoy, and how it is going"))
	}
	me := []menuChoice{explained("My tasks", "tasks", "favours people have asked of you")}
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
				actions = append(actions, menuChoice{label: noted(cmd, scene.WorkBench), value: cmd})
			}
			items = append(items, menuChoice{label: t.Name + "…", items: actions})
		}
		if len(items) > 0 {
			me = append([]menuChoice{opens("What I’m carrying", "use, read, eat or put down something you hold", items)}, me...)
		}
	}
	me = append(me, opens("About me", "my character, mentor, hobbies and places I know", details))
	out := []menuChoice{opens("My things", "tasks, money, hobbies and what you carry", me)}
	// Settings, in four (owner, 24 December 2026: "it has gotten kind of big").
	game := []menuChoice{explained("Difficulty and saving", "difficulty", "the level you chose, and what it means"), explained("Map key", "key", "what the marks on the map stand for")}
	var told, look, playing []menuChoice
	if creepAllowed(scene.Difficulty) {
		game = append(game, explained("The Creep Sheet", "creep sheet", "everything about everyone in town, on a page of its own"))
		if len(scene.People) > 0 {
			game = append(game, explained("The Creep Sheet for who I can see", "creep sheet here", "the same, for the people in sight"))
		}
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
		told = append(told, narration)
		playing = append(playing, autoplay)
		look = append(look, animate)
	}
	look = append(fontMenu(s.web != nil), look...)
	if s.paints != nil {
		c := []menuChoice{explained("Turn colours on", "colours on", "names, speech and places each in their own colour")}
		if s.paints.on {
			c = []menuChoice{explained("What the colours mean", "colours", "a short list, in the terminal"), explained("Turn colours off", "colours off", "plain text in the terminal")}
		}
		look = append(look, c...)
	}
	look = append(look, figureMenu())
	if s.emojis != nil {
		pictures := explained("Turn emojis on", "emojis on", "beside a line, how it landed")
		faces := explained("Text faces for emojis", "emojis faces", "¯\\_(ツ)_/¯ and the like, in their place")
		off := explained("Turn emojis off", "emojis off", "the words alone")
		both := explained("Pictures and text faces", "emojis both", "😄 ¯\\_(ツ)_/¯ together, beside a line")
		switch {
		case !s.emojis.on:
			told = append(told, pictures, faces, both)
		case s.emojis.both:
			told = append(told, explained("Picture emojis only", "emojis on", "😄 and the like"), explained("Text faces only", "emojis faces", "¯\\_(ツ)_/¯ and the like"), off)
		case s.emojis.faces:
			told = append(told, explained("Picture emojis", "emojis on", "😄 and the like, in the faces' place"), both, off)
		default:
			told = append(told, faces, both, off)
		}
	}
	if s.braces != nil {
		c := explained("Show {} around filled-in words", "slots on", "see how the game builds sentences, like {this}")
		if s.braces.showing() {
			c = menuChoice{label: "Hide {} around filled-in words", value: "slots off"}
		}
		told = append(told, c)
	}
	if s.mouse != nil && (s.web != nil || s.screen != nil) {
		m := explained("Turn the mouse on", "mouse on", "point at the map to see what's there, and click it")
		if s.mouse.terminal || s.mouse.page && s.screen == nil {
			m = explained("Turn the mouse off", "mouse off", "the map stops answering to pointing and clicking")
		}
		playing = append(playing, m)
		if s.mouse.page && !s.mouse.terminal && s.screen != nil {
			playing = append(playing, menuChoice{label: "Turn the page's mouse off", value: "mouse off"})
		}
	}
	playing = append(playing, resolutionMenu())
	if town := sessionTown(s); town != nil && town.Builds() {
		c := explained("Hear less about building", "building talk off", "people don't bring up what's going up or coming down")
		if town.Entities[s.player].NoBuildTalk {
			c = explained("Hear about building again", "building talk on", "what's going up, and what's coming down")
		}
		told = append(told, c)
	}
	if town := sessionTown(s); town != nil && town.CloseCompanyOn() {
		evenings := menuChoice{label: "Have private evenings told in full", value: "scenes full"}
		if town.ScenesFull {
			evenings = menuChoice{label: "Have private evenings cut away", value: "scenes cut"}
		}
		told = append(told, evenings)
	}
	if s.clock != nil {
		c := explained("Use the 12-hour clock", "clock 12", "times such as 7:05 pm, not 19:05")
		if s.clock.twelve {
			c = explained("Use the 24-hour clock", "clock 24", "military time")
		}
		playing = append(playing, c)
	}
	if s.web != nil {
		c := explained("Turn the sound on", "sound on", "the page plays the music you can hear")
		if readStyle().Sound == "on" {
			c = menuChoice{label: "Turn the sound off", value: "sound off"}
		}
		playing = append(playing, c)
	}
	if s.tips != nil {
		c := explained("Hide the tips", "tips off", "these few words beside each choice, and the notes on the page's buttons")
		if s.tips.hidden() {
			c = menuChoice{label: "Show the tips", value: "tips on"}
		}
		playing = append(playing, c)
	}
	gameNote := "difficulty, saving and the map key"
	if creepAllowed(scene.Difficulty) {
		gameNote = "difficulty, saving, the map key and the Creep Sheet"
	}
	settings := []menuChoice{opens("The game", gameNote, game)}
	for _, g := range []struct {
		label, note string
		items       []menuChoice
	}{
		{"How turns are told", "narration, emojis, private evenings, {} around filled-in words", told},
		{"The look of the page", "text size, fonts, colours, your figure, animations", look},
		{"Playing", "cards, the mouse, the clock, the tips, choosing your words", playing},
	} {
		if len(g.items) > 0 {
			settings = append(settings, opens(g.label, g.note, g.items))
		}
	}
	staying(settings)
	return append(out, opens("Settings", "the game, how turns are told, the look of the page, playing", settings))
}

// waitMenu is letting time go by: a planned day, or waiting.
func (s townSession) waitMenu(scene simulation.Scene, options []simulation.ActionOption) (items []menuChoice) {
	if scene.Clock == "" || !offers(options, simulation.ActionWait) {
		return nil
	}
	if s.waits != nil && s.waits.ok {
		items = append(items, explained("Keep waiting", "keep waiting", "go on with the wait that stopped early"))
	}
	if s.waits != nil && s.waits.task != "" && !s.waits.game {
		items = append(items, explained("Carry on", "carry on", "go back to what you were doing"))
	}
	if plans := s.planMenu(scene); len(plans) > 0 {
		items = append(items, opens("Plan the day", "say what the time's for, and it plays by itself until something needs you", plans))
	}
	items = append(items, explained("Wait an hour", "wait an hour", "it stops early if someone wants you or something happens"))
	var until, minutes []menuChoice
	for _, when := range []string{"early morning", "morning", "noon", "afternoon", "evening", "late evening", "night"} {
		until = append(until, menuChoice{label: "Wait until " + when, value: "wait until " + when})
	}
	for _, n := range []string{"5", "10", "15", "30", "45"} {
		minutes = append(minutes, menuChoice{label: "Wait " + n + " minutes", value: "wait " + n})
	}
	until = append(until, menuChoice{label: "Wait until a time…" + noteMark + "you type it, such as 7pm", value: "wait until ", ask: "What time"})
	minutes = append(minutes, menuChoice{label: "Wait another number of minutes…" + noteMark + "you type how many", value: "wait ", ask: "How many minutes"})
	return append(items, opens("Wait until", "a part of the day, or a time you type", until), opens("Wait some minutes", "5 to 45, or as many as you type", minutes))
}

// aboutMe reports whether someone is asking who they are.
func aboutMe(line string) bool {
	switch line {
	case "about me", "who am i", "who am i?", "my name", "what's my name", "what's my name?":
		return true
	}
	return false
}
